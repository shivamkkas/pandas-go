// pkg/storage/array.go
package storage

import (
	"fmt"
	"pandas/pkg/dtype"
)

// Array represents the base interface for all array types
type Array interface {
	Len() int
	Get(i int) interface{}
	GetTyped(i int) (interface{}, bool) // Returns value and null status
	Set(i int, value interface{}) error
	Slice(start, end int) Array
	DataType() dtype.Type
	Copy() Array
	IsNull(i int) bool
	SetNull(i int)
	Append(value any) error
	Extend(other Array) error
	Filter(mask []bool) Array
	Take(indices []int) Array
	NullCount() int
}

// BaseArray provides common functionality
type BaseArray struct {
	dataType dtype.Type
	length   int
	nulls    []bool
}

func (ba *BaseArray) Len() int {
	return ba.length
}

func (ba *BaseArray) DataType() dtype.Type {
	return ba.dataType
}

func (ba *BaseArray) IsNull(i int) bool {
	if i < 0 || i >= ba.length {
		return false
	}
	return ba.nulls != nil && ba.nulls[i]
}

func (ba *BaseArray) SetNull(i int) {
	if i < 0 || i >= ba.length {
		return
	}
	if ba.nulls == nil {
		ba.nulls = make([]bool, ba.length)
	}
	ba.nulls[i] = true
}

func (ba *BaseArray) NullCount() int {
	if ba.nulls == nil {
		return 0
	}
	count := 0
	for _, isNull := range ba.nulls {
		if isNull {
			count++
		}
	}
	return count
}

func (ba *BaseArray) ensureNullsCapacity(capacity int) {
	if ba.nulls == nil && capacity > 0 {
		ba.nulls = make([]bool, capacity)
	} else if len(ba.nulls) < capacity {
		newNulls := make([]bool, capacity)
		copy(newNulls, ba.nulls)
		ba.nulls = newNulls
	}
}

// TypedArray represents a strongly-typed array
type TypedArray[T any] struct {
	BaseArray
	data []T
}

func NewTypedArray[T any](dataType dtype.Type, capacity int) *TypedArray[T] {
	return &TypedArray[T]{
		BaseArray: BaseArray{
			dataType: dataType,
			length:   0,
		},
		data: make([]T, 0, capacity),
	}
}

func NewTypedArrayFromSlice[T any](dataType dtype.Type, data []T) *TypedArray[T] {
	result := &TypedArray[T]{
		BaseArray: BaseArray{
			dataType: dataType,
			length:   len(data),
		},
		data: make([]T, len(data)),
	}
	copy(result.data, data)
	return result
}

func (ta *TypedArray[T]) Get(i int) interface{} {
	if i < 0 || i >= ta.length {
		return nil
	}
	if ta.IsNull(i) {
		return nil
	}
	return ta.data[i]
}

func (ta *TypedArray[T]) GetTyped(i int) (interface{}, bool) {
	if i < 0 || i >= ta.length {
		return nil, false
	}
	if ta.IsNull(i) {
		return nil, true // null value
	}
	return ta.data[i], false
}

func (ta *TypedArray[T]) Set(i int, value interface{}) error {
	if i < 0 {
		return fmt.Errorf("negative index not allowed")
	}

	// Expand array if necessary
	if i >= len(ta.data) {
		newSize := i + 1
		if newSize > cap(ta.data) {
			newCap := cap(ta.data) * 2
			if newCap < newSize {
				newCap = newSize
			}
			newData := make([]T, newSize, newCap)
			copy(newData, ta.data)
			ta.data = newData
		} else {
			ta.data = ta.data[:newSize]
		}
		ta.ensureNullsCapacity(newSize)
	}

	if value == nil {
		ta.SetNull(i)
		return nil
	}

	converted, err := ta.dataType.Convert(value)
	if err != nil {
		return err
	}

	typedValue, ok := converted.(T)
	if !ok {
		return fmt.Errorf("type mismatch: expected %T, got %T", *new(T), converted)
	}

	ta.data[i] = typedValue
	if i >= ta.length {
		ta.length = i + 1
	}

	// Clear null flag if it was set
	if ta.nulls != nil && i < len(ta.nulls) {
		ta.nulls[i] = false
	}

	return nil
}

func (ta *TypedArray[T]) Append(value interface{}) error {
	if value == nil {
		ta.data = append(ta.data, *new(T)) // zero value
		ta.length++
		ta.ensureNullsCapacity(ta.length)
		ta.SetNull(ta.length - 1)
		return nil
	}

	converted, err := ta.dataType.Convert(value)
	if err != nil {
		return err
	}

	typedValue, ok := converted.(T)
	if !ok {
		return fmt.Errorf("type mismatch: expected %T, got %T", *new(T), converted)
	}

	ta.data = append(ta.data, typedValue)
	ta.length++

	if ta.nulls != nil {
		ta.nulls = append(ta.nulls, false)
	}

	return nil
}

func (ta *TypedArray[T]) Extend(other Array) error {
	otherTyped, ok := other.(*TypedArray[T])
	if !ok {
		return fmt.Errorf("cannot extend with different array type")
	}

	oldLen := ta.length
	newLen := ta.length + otherTyped.length

	// Expand data slice
	if cap(ta.data) < newLen {
		newCap := cap(ta.data) * 2
		if newCap < newLen {
			newCap = newLen
		}
		newData := make([]T, newLen, newCap)
		copy(newData, ta.data)
		ta.data = newData
	} else {
		ta.data = ta.data[:newLen]
	}

	// Copy data
	copy(ta.data[oldLen:], otherTyped.data)

	// Handle nulls
	if otherTyped.nulls != nil {
		ta.ensureNullsCapacity(newLen)
		copy(ta.nulls[oldLen:], otherTyped.nulls)
	}

	ta.length = newLen
	return nil
}

func (ta *TypedArray[T]) Slice(start, end int) Array {
	if start < 0 || end > ta.length || start > end {
		return nil
	}

	result := &TypedArray[T]{
		BaseArray: BaseArray{
			dataType: ta.dataType,
			length:   end - start,
		},
		data: make([]T, end-start),
	}

	copy(result.data, ta.data[start:end])

	if ta.nulls != nil {
		result.nulls = make([]bool, end-start)
		copy(result.nulls, ta.nulls[start:end])
	}

	return result
}

func (ta *TypedArray[T]) Filter(mask []bool) Array {
	if len(mask) != ta.length {
		return nil
	}

	// Count true values
	count := 0
	for _, include := range mask {
		if include {
			count++
		}
	}

	result := &TypedArray[T]{
		BaseArray: BaseArray{
			dataType: ta.dataType,
			length:   count,
		},
		data: make([]T, 0, count),
	}

	var resultNulls []bool
	if ta.nulls != nil {
		resultNulls = make([]bool, 0, count)
	}

	for i, include := range mask {
		if include {
			result.data = append(result.data, ta.data[i])
			if ta.nulls != nil {
				resultNulls = append(resultNulls, ta.nulls[i])
			}
		}
	}

	result.nulls = resultNulls
	return result
}

func (ta *TypedArray[T]) Take(indices []int) Array {
	result := &TypedArray[T]{
		BaseArray: BaseArray{
			dataType: ta.dataType,
			length:   len(indices),
		},
		data: make([]T, len(indices)),
	}

	var resultNulls []bool
	if ta.nulls != nil {
		resultNulls = make([]bool, len(indices))
	}

	for i, idx := range indices {
		if idx >= 0 && idx < ta.length {
			result.data[i] = ta.data[idx]
			if ta.nulls != nil {
				resultNulls[i] = ta.nulls[idx]
			}
		} else {
			// Invalid index - set as null
			result.data[i] = *new(T)
			if resultNulls != nil {
				resultNulls[i] = true
			}
		}
	}

	result.nulls = resultNulls
	return result
}

func (ta *TypedArray[T]) Copy() Array {
	result := &TypedArray[T]{
		BaseArray: BaseArray{
			dataType: ta.dataType,
			length:   ta.length,
		},
		data: make([]T, ta.length),
	}

	copy(result.data, ta.data)

	if ta.nulls != nil {
		result.nulls = make([]bool, ta.length)
		copy(result.nulls, ta.nulls)
	}

	return result
}

// Factory functions for common array types
func NewInt64Array(capacity int) *TypedArray[int64] {
	return NewTypedArray[int64](dtype.Int64Type, capacity)
}

func NewFloat64Array(capacity int) *TypedArray[float64] {
	return NewTypedArray[float64](dtype.Float64Type, capacity)
}

func NewStringArray(capacity int) *TypedArray[string] {
	return NewTypedArray[string](dtype.StringType, capacity)
}
