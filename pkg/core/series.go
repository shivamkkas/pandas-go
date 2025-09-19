package core

import (
	"math"
	"sort"
)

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
func (s Series) IsNumeric() bool {
	return s.DataType == Integer || s.DataType == Float
}

// Count returns the number of non-nil values
func (s *Series) Count() int {
	count := 0
	for _, v := range s.Data {
		if v != nil {
			count++
		}
	}
	return count
}

// Mean calculates the mean of numeric series
func (s *Series) Mean() float64 {
	if !s.IsNumeric() {
		return math.NaN()
	}
	vals := numericValues(s.Data)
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
	return sum(numericValues(s.Data))
}

// Min returns the minimum value of numeric series
func (s *Series) Min() float64 {
	if !s.IsNumeric() {
		return math.NaN()
	}
	vals := numericValues(s.Data)
	if len(vals) == 0 {
		return math.NaN()
	}
	min := vals[0]
	for _, v := range vals[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

// Max returns the maximum value of numeric series
func (s *Series) Max() float64 {
	if !s.IsNumeric() {
		return math.NaN()
	}
	vals := numericValues(s.Data)
	if len(vals) == 0 {
		return math.NaN()
	}
	max := vals[0]
	for _, v := range vals[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// Median returns the median value of numeric series
func (s *Series) Median() float64 {
	if !s.IsNumeric() {
		return math.NaN()
	}
	vals := numericValues(s.Data)
	if len(vals) == 0 {
		return math.NaN()
	}
	sort.Float64s(vals)
	n := len(vals)
	if n%2 == 0 {
		return (vals[n/2-1] + vals[n/2]) / 2
	}
	return vals[n/2]
}

// Var returns the variance of numeric series
func (s *Series) Var() float64 {
	if !s.IsNumeric() {
		return math.NaN()
	}
	vals := numericValues(s.Data)
	n := float64(len(vals))
	if n == 0 {
		return math.NaN()
	}
	mean := s.Mean()
	var sumSq float64
	for _, v := range vals {
		diff := v - mean
		sumSq += diff * diff
	}
	return sumSq / n
}

// Std returns the standard deviation of numeric series
func (s *Series) Std() float64 {
	return math.Sqrt(s.Var())
}

// Describe returns a summary of the Series similar to pandas describe()
func (s *Series) Describe() map[string]any {
	summary := make(map[string]any)
	summary["count"] = s.Count()

	if s.IsNumeric() {
		summary["mean"] = s.Mean()
		summary["std"] = s.Std()
		summary["min"] = s.Min()
		summary["median"] = s.Median()
		summary["max"] = s.Max()
		summary["sum"] = s.Sum()
	}
	return summary
}
func (s *Series) Abs() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			newData[i] = math.Abs(f)
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Round rounds numeric data to given decimals
func (s *Series) Round(decimals int) Series {
	if !s.IsNumeric() {
		return *s
	}
	factor := math.Pow(10, float64(decimals))
	newData := make([]any, len(s.Data))
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			newData[i] = math.Round(f*factor) / factor
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Cumsum returns cumulative sum
func (s *Series) Cumsum() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	sum := 0.0
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			sum += f
			newData[i] = sum
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Cumprod returns cumulative product
func (s *Series) Cumprod() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	prod := 1.0
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			prod *= f
			newData[i] = prod
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Cummin returns cumulative minimum
func (s *Series) Cummin() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	min := math.Inf(1)
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			if f < min {
				min = f
			}
			newData[i] = min
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Cummax returns cumulative maximum
func (s *Series) Cummax() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	max := math.Inf(-1)
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			if f > max {
				max = f
			}
			newData[i] = max
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Diff returns first discrete difference of elements
func (s *Series) Diff() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	var prev float64
	first := true
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			if first {
				newData[i] = nil
				prev = f
				first = false
			} else {
				newData[i] = f - prev
				prev = f
			}
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// PctChange returns percentage change between elements
func (s *Series) PctChange() Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	var prev float64
	first := true
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			if first {
				newData[i] = nil
				prev = f
				first = false
			} else {
				if prev != 0 {
					newData[i] = (f - prev) / prev
				} else {
					newData[i] = nil
				}
				prev = f
			}
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Shift shifts values by n positions (positive = down, negative = up)
func (s *Series) Shift(n int) Series {
	newData := make([]any, len(s.Data))
	for i := range s.Data {
		j := i - n
		if j >= 0 && j < len(s.Data) {
			newData[i] = s.Data[j]
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Clip limits values between lower and upper bounds
func (s *Series) Clip(lower, upper float64) Series {
	if !s.IsNumeric() {
		return *s
	}
	newData := make([]any, len(s.Data))
	for i, v := range s.Data {
		if f, ok := toFloat64(v); ok {
			if f < lower {
				newData[i] = lower
			} else if f > upper {
				newData[i] = upper
			} else {
				newData[i] = f
			}
		} else {
			newData[i] = nil
		}
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Apply applies a custom function to each element
func (s *Series) Apply(fn func(any) any) Series {
	newData := make([]any, len(s.Data))
	for i, v := range s.Data {
		newData[i] = fn(v)
	}
	return NewSeries(s.Name, newData, s.DataType)
}

// Map is alias for Apply
func (s *Series) Map(fn func(any) any) Series {
	return s.Apply(fn)
}
