// pkg/index/multi.go
package index

import (
	"fmt"
)

type MultiIndex struct {
	Levels [][]any // Unique values per level
	Codes  [][]int // Indexes into Levels for each row
}

// NewMultiIndex creates a new MultiIndex from levels and codes.
func NewMultiIndex(levels [][]any, codes [][]int) *MultiIndex {
	// Basic validation
	if len(levels) == 0 || len(codes) == 0 {
		panic("levels and codes must not be empty")
	}
	if len(codes) != len(levels) {
		panic("number of code slices must match number of levels")
	}
	// All codes must have the same length
	n := len(codes[0])
	for i := range codes {
		if len(codes[i]) != n {
			panic(fmt.Sprintf("codes length mismatch: level %d has %d, expected %d", i, len(codes[i]), n))
		}
	}

	return &MultiIndex{Levels: levels, Codes: codes}
}

// Len returns the number of rows in the MultiIndex
func (mi *MultiIndex) Len() int {
	if len(mi.Codes) == 0 {
		return 0
	}
	return len(mi.Codes[0])
}

// NLevels returns the number of levels
func (mi *MultiIndex) NLevels() int {
	return len(mi.Levels)
}

// Get returns the tuple (as []any) for the i-th row
func (mi *MultiIndex) Get(i int) []any {
	if i < 0 || i >= mi.Len() {
		panic(fmt.Sprintf("index out of range: %d", i))
	}
	tuple := make([]any, len(mi.Levels))
	for level := range mi.Levels {
		code := mi.Codes[level][i]
		tuple[level] = mi.Levels[level][code]
	}
	return tuple
}

// Locate finds all positions matching a given tuple of labels.
// Example: mi.Locate([]any{"A", "x"})
func (mi *MultiIndex) Locate(labels []any) ([]int, bool) {
	if len(labels) != mi.NLevels() {
		return nil, false
	}

	var positions []int
	for i := 0; i < mi.Len(); i++ {
		match := true
		for level := range mi.Levels {
			expected := labels[level]
			actual := mi.Levels[level][mi.Codes[level][i]]
			if expected != actual {
				match = false
				break
			}
		}
		if match {
			positions = append(positions, i)
		}
	}
	return positions, len(positions) > 0
}

// Slice returns a new MultiIndex with rows [start:end]
func (mi *MultiIndex) Slice(start, end int) *MultiIndex {
	if start < 0 || end > mi.Len() || start > end {
		panic("invalid slice bounds")
	}

	newCodes := make([][]int, len(mi.Codes))
	for level := range mi.Codes {
		newCodes[level] = append([]int{}, mi.Codes[level][start:end]...)
	}

	return &MultiIndex{
		Levels: mi.Levels,
		Codes:  newCodes,
	}
}

// Copy creates a deep copy of the MultiIndex
func (mi *MultiIndex) Copy() *MultiIndex {
	newLevels := make([][]any, len(mi.Levels))
	for i := range mi.Levels {
		newLevels[i] = append([]any{}, mi.Levels[i]...)
	}

	newCodes := make([][]int, len(mi.Codes))
	for i := range mi.Codes {
		newCodes[i] = append([]int{}, mi.Codes[i]...)
	}

	return &MultiIndex{Levels: newLevels, Codes: newCodes}
}

// String representation
func (mi *MultiIndex) String() string {
	result := ""
	for i := 0; i < mi.Len() && i < 10; i++ {
		result += fmt.Sprintf("%v\n", mi.Get(i))
	}
	if mi.Len() > 10 {
		result += "...\n"
	}
	result += fmt.Sprintf("MultiIndex: %d rows x %d levels", mi.Len(), mi.NLevels())
	return result
}
