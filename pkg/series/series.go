// pkg/series/series.go
package series

import (
	"fmt"
	"pandas/pkg/dtype"
	"pandas/pkg/index"
	"pandas/pkg/storage"
)

// Series represents a one-dimensional array with an index.
// All fields are exported so they can be accessed globally.
type Series struct {
	Data  storage.Array
	Index index.Index
	Name  string
}

// NewSeries creates a new Series from a slice of values
func NewSeries(values any, options ...SeriesOption) (*Series, error) {
	s := &Series{}

	// Apply options
	for _, opt := range options {
		opt(s)
	}

	// Determine data type and create array
	switch vals := values.(type) {
	case []int64:
		s.Data = storage.NewTypedArray[int64](dtype.Int64Type, len(vals))
		for _, v := range vals {
			s.Data.(*storage.TypedArray[int64]).Append(v)
		}
	case []float64:
		s.Data = storage.NewTypedArray[float64](dtype.Float64Type, len(vals))
		for _, v := range vals {
			s.Data.(*storage.TypedArray[float64]).Append(v)
		}
	case []string:
		s.Data = storage.NewTypedArray[string](dtype.StringType, len(vals))
		for _, v := range vals {
			s.Data.(*storage.TypedArray[string]).Append(v)
		}
	default:
		return nil, fmt.Errorf("unsupported data type: %T", values)
	}

	// Create default index if not provided
	if s.Index == nil {
		s.Index = index.NewRangeIndex(0, s.Data.Len(), 1)
	}

	return s, nil
}

// SeriesOption represents options for Series creation
type SeriesOption func(*Series)

func WithName(name string) SeriesOption {
	return func(s *Series) {
		s.Name = name
	}
}

func WithIndex(idx index.Index) SeriesOption {
	return func(s *Series) {
		s.Index = idx
	}
}

// Basic accessors
func (s *Series) Len() int {
	return s.Data.Len()
}

func (s *Series) DataType() dtype.Type {
	return s.Data.DataType()
}

// Get value by position
func (s *Series) Get(i int) any {
	return s.Data.Get(i)
}

// Get value by index label
func (s *Series) Loc(label any) any {
	if pos, found := s.Index.Locate(label); found {
		return s.Data.Get(pos)
	}
	return nil
}

// Set value by position
func (s *Series) Set(i int, value any) error {
	return s.Data.Set(i, value)
}

// Slice returns a new Series with selected range
func (s *Series) Slice(start, end int) *Series {
	return &Series{
		Data:  s.Data.Slice(start, end),
		Index: s.Index.Slice(start, end),
		Name:  s.Name,
	}
}

// Head returns first n elements
func (s *Series) Head(n int) *Series {
	if n > s.Len() {
		n = s.Len()
	}
	return s.Slice(0, n)
}

// Tail returns last n elements
func (s *Series) Tail(n int) *Series {
	length := s.Len()
	if n > length {
		n = length
	}
	return s.Slice(length-n, length)
}

// Copy creates a deep copy of the Series
func (s *Series) Copy() *Series {
	return &Series{
		Data:  s.Data.Copy(),
		Index: s.Index.Copy(),
		Name:  s.Name,
	}
}

// String representation
func (s *Series) String() string {
	result := ""
	length := s.Len()
	if length == 0 {
		result = "Empty Series"
	} else {
		for i := 0; i < length && i < 10; i++ {
			indexVal := s.Index.Get(i)
			dataVal := s.Data.Get(i)
			result += fmt.Sprintf("%v    %v\n", indexVal, dataVal)
		}
		if length > 10 {
			result += "...\n"
		}
	}

	if s.Name != "" {
		result += fmt.Sprintf("Name: %s, ", s.Name)
	}
	result += fmt.Sprintf("Length: %d, dtype: %s", length, s.Data.DataType().Name())

	return result
}
func (s *Series) GetName() string {
	return s.Name
}
func (s *Series) GetData() storage.Array {
	return s.Data
}
