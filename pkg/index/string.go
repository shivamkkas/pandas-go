// pkg/index/string.go
package index

import (
	"fmt"
)

// StringIndex represents an index backed by a slice of strings
type StringIndex struct {
	Labels []string
	name   string
}

// NewStringIndex creates a new StringIndex from a slice of strings
func NewStringIndex(labels []string) Index {
	return &StringIndex{Labels: append([]string{}, labels...)} // copy to avoid aliasing
}

// Len returns the number of labels
func (si *StringIndex) Len() int {
	return len(si.Labels)
}

// Get returns the i-th label (implements Index)
func (si *StringIndex) Get(i int) any {
	if i < 0 || i >= len(si.Labels) {
		panic(fmt.Sprintf("index out of range: %d", i))
	}
	return si.Labels[i]
}

// Locate finds the position of a given label (implements Index)
func (si *StringIndex) Locate(value any) (int, bool) {
	str, ok := value.(string)
	if !ok {
		return -1, false
	}
	for i, l := range si.Labels {
		if l == str {
			return i, true
		}
	}
	return -1, false
}

// Slice returns a new StringIndex with labels[start:end] (implements Index)
func (si *StringIndex) Slice(start, end int) Index {
	if start < 0 || end > len(si.Labels) || start > end {
		panic(fmt.Sprintf("invalid slice bounds [%d:%d] for length %d", start, end, len(si.Labels)))
	}
	newLabels := append([]string{}, si.Labels[start:end]...)
	return &StringIndex{Labels: newLabels, name: si.name}
}

// Copy creates a deep copy of the StringIndex (implements Index)
func (si *StringIndex) Copy() Index {
	newLabels := append([]string{}, si.Labels...)
	return &StringIndex{Labels: newLabels, name: si.name}
}

// Name returns the name of the index (implements Index)
func (si *StringIndex) Name() string {
	return si.name
}

// SetName sets the name of the index (implements Index)
func (si *StringIndex) SetName(name string) {
	si.name = name
}

// Append creates a new StringIndex with an additional label
func (si *StringIndex) Append(label string) *StringIndex {
	newLabels := append(append([]string{}, si.Labels...), label)
	return &StringIndex{Labels: newLabels, name: si.name}
}

// String prints a human-readable representation of the StringIndex
func (si *StringIndex) String() string {
	result := ""
	length := len(si.Labels)

	// Print first 10 elements
	limit := length
	if limit > 10 {
		limit = 10
	}
	for i := 0; i < limit; i++ {
		result += fmt.Sprintf("%d    %s\n", i, si.Labels[i])
	}
	if length > 10 {
		result += "...\n"
	}
	if si.name != "" {
		result += fmt.Sprintf("Name: %s, ", si.name)
	}
	result += fmt.Sprintf("StringIndex: %d labels", length)
	return result
}
