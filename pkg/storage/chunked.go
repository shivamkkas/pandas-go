// pkg/storage/chunked.go
package storage

import (
	"fmt"
	"pandas/pkg/dtype"
)

// ChunkedArray represents an array composed of multiple chunks
// This is useful for large datasets that don't fit in memory
type ChunkedArray struct {
	chunks   []Array
	dataType dtype.Type
	length   int
}

func NewChunkedArray(dataType dtype.Type) *ChunkedArray {
	return &ChunkedArray{
		chunks:   make([]Array, 0),
		dataType: dataType,
		length:   0,
	}
}

func (ca *ChunkedArray) AddChunk(chunk Array) error {
	if chunk.DataType().Name() != ca.dataType.Name() {
		return fmt.Errorf("chunk data type mismatch")
	}
	ca.chunks = append(ca.chunks, chunk)
	ca.length += chunk.Len()
	return nil
}

func (ca *ChunkedArray) Len() int {
	return ca.length
}

func (ca *ChunkedArray) DataType() dtype.Type {
	return ca.dataType
}

func (ca *ChunkedArray) Get(i int) interface{} {
	if i < 0 || i >= ca.length {
		return nil
	}

	offset := 0
	for _, chunk := range ca.chunks {
		if i < offset+chunk.Len() {
			return chunk.Get(i - offset)
		}
		offset += chunk.Len()
	}
	return nil
}

func (ca *ChunkedArray) GetTyped(i int) (interface{}, bool) {
	if i < 0 || i >= ca.length {
		return nil, false
	}

	offset := 0
	for _, chunk := range ca.chunks {
		if i < offset+chunk.Len() {
			return chunk.GetTyped(i - offset)
		}
		offset += chunk.Len()
	}
	return nil, false
}

func (ca *ChunkedArray) Set(i int, value interface{}) error {
	if i < 0 || i >= ca.length {
		return fmt.Errorf("index out of bounds")
	}

	offset := 0
	for _, chunk := range ca.chunks {
		if i < offset+chunk.Len() {
			return chunk.Set(i-offset, value)
		}
		offset += chunk.Len()
	}
	return fmt.Errorf("index out of bounds")
}

func (ca *ChunkedArray) IsNull(i int) bool {
	if i < 0 || i >= ca.length {
		return false
	}

	offset := 0
	for _, chunk := range ca.chunks {
		if i < offset+chunk.Len() {
			return chunk.IsNull(i - offset)
		}
		offset += chunk.Len()
	}
	return false
}

func (ca *ChunkedArray) SetNull(i int) {
	if i < 0 || i >= ca.length {
		return
	}

	offset := 0
	for _, chunk := range ca.chunks {
		if i < offset+chunk.Len() {
			chunk.SetNull(i - offset)
			return
		}
		offset += chunk.Len()
	}
}

func (ca *ChunkedArray) NullCount() int {
	count := 0
	for _, chunk := range ca.chunks {
		count += chunk.NullCount()
	}
	return count
}

func (ca *ChunkedArray) Slice(start, end int) Array {
	if start < 0 || end > ca.length || start > end {
		return nil
	}

	result := NewChunkedArray(ca.dataType)

	offset := 0
	for _, chunk := range ca.chunks {
		chunkEnd := offset + chunk.Len()

		if start >= chunkEnd {
			offset = chunkEnd
			continue
		}

		if end <= offset {
			break
		}

		chunkStart := max(0, start-offset)
		chunkEndSlice := min(chunk.Len(), end-offset)

		if chunkStart < chunkEndSlice {
			sliced := chunk.Slice(chunkStart, chunkEndSlice)
			result.AddChunk(sliced)
		}

		offset = chunkEnd
	}

	return result
}

func (ca *ChunkedArray) Copy() Array {
	result := NewChunkedArray(ca.dataType)
	for _, chunk := range ca.chunks {
		result.AddChunk(chunk.Copy())
	}
	return result
}

func (ca *ChunkedArray) Append(value interface{}) error {
	// Add to last chunk if it exists and has capacity
	if len(ca.chunks) > 0 {
		lastChunk := ca.chunks[len(ca.chunks)-1]
		if err := lastChunk.Append(value); err == nil {
			ca.length++
			return nil
		}
	}

	// Create new chunk if needed
	var newChunk Array
	switch ca.dataType {
	case dtype.Int64Type:
		newChunk = NewInt64Array(1024) // Default chunk size
	case dtype.Float64Type:
		newChunk = NewFloat64Array(1024)
	case dtype.StringType:
		newChunk = NewStringArray(1024)
	default:
		return fmt.Errorf("unsupported data type for chunked array")
	}

	if err := newChunk.Append(value); err != nil {
		return err
	}

	ca.chunks = append(ca.chunks, newChunk)
	ca.length++
	return nil
}

func (ca *ChunkedArray) Extend(other Array) error {
	otherChunked, ok := other.(*ChunkedArray)
	if ok {
		for _, chunk := range otherChunked.chunks {
			if err := ca.AddChunk(chunk.Copy()); err != nil {
				return err
			}
		}
		return nil
	}

	// Add single array as chunk
	return ca.AddChunk(other.Copy())
}

func (ca *ChunkedArray) Filter(mask []bool) Array {
	if len(mask) != ca.length {
		return nil
	}

	result := NewChunkedArray(ca.dataType)
	maskOffset := 0

	for _, chunk := range ca.chunks {
		chunkLen := chunk.Len()
		chunkMask := mask[maskOffset : maskOffset+chunkLen]
		filtered := chunk.Filter(chunkMask)
		if filtered.Len() > 0 {
			result.AddChunk(filtered)
		}
		maskOffset += chunkLen
	}

	return result
}

func (ca *ChunkedArray) Take(indices []int) Array {
	result := NewChunkedArray(ca.dataType)

	// Group indices by chunk
	chunkIndices := make(map[int][]int)
	chunkOffsets := make([]int, len(ca.chunks)+1)

	offset := 0
	for i, chunk := range ca.chunks {
		chunkOffsets[i] = offset
		offset += chunk.Len()
	}
	chunkOffsets[len(ca.chunks)] = offset

	for _, globalIdx := range indices {
		for chunkIdx, _ := range ca.chunks {
			if globalIdx >= chunkOffsets[chunkIdx] && globalIdx < chunkOffsets[chunkIdx+1] {
				localIdx := globalIdx - chunkOffsets[chunkIdx]
				if chunkIndices[chunkIdx] == nil {
					chunkIndices[chunkIdx] = make([]int, 0)
				}
				chunkIndices[chunkIdx] = append(chunkIndices[chunkIdx], localIdx)
				break
			}
		}
	}

	// Take from each chunk
	for chunkIdx, localIndices := range chunkIndices {
		taken := ca.chunks[chunkIdx].Take(localIndices)
		if taken.Len() > 0 {
			result.AddChunk(taken)
		}
	}

	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
