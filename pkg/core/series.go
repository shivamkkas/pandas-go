package core

import "math"

// Series represents a single column of data
type Series struct {
	Name     string
	Data     []any
	DataType DataType
}

func NewSeries(name string, data []any, dataType DataType) Series {
	if dataType == Unknown {
		dataType = inferType(data)
	}
	return Series{
		Name:     name,
		Data:     data,
		DataType: dataType,
	}
}

// IsNumeric returns true if the Series contains numeric data
func (s Series) IsNumeric() bool {
	return s.DataType == Integer || s.DataType == Float
}

// Mean calculates the mean of numeric series
func (s *Series) Mean() float64 {
	if !s.IsNumeric() {
		return math.NaN()
	}

	vals := []float64{}
	for _, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			vals = append(vals, f)
		}
	}

	if len(vals) == 0 {
		return math.NaN()
	}
	return sum(vals) / float64(len(vals))
}

// Sum calculates the sum of numeric series
func (s *Series) Sum() float64 {
	if !s.IsNumeric() {
		return 0
	}
	vals := []float64{}
	for _, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			vals = append(vals, f)
		}
	}
	return sum(vals)
}
