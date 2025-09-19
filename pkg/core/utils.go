package core

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// DataType represents the type of data in the series
type DataType int

const (
	String DataType = iota
	Integer
	Float
	Boolean
	DateTime
	Unknown
)

func inferType(colData []any) DataType {
	if len(colData) == 0 {
		return String
	}

	switch colData[0].(type) {
	case int:
		return Integer
	case int8:
		return Integer
	case int16:
		return Integer
	case int32:
		return Integer
	case int64:
		return Integer
	case uint:
		return Integer
	case uint8:
		return Integer
	case uint16:
		return Integer
	case uint32:
		return Integer
	case uint64:
		return Integer
	case float32:
		return Float
	case float64:
		return Float
	case bool:
		return Boolean
	case string:
		return String
	case []byte:
		return String
	case time.Time:
		return DateTime
	case nil:
		// For nil values, check other elements to infer type
		if len(colData) > 1 {
			return inferType(colData[1:])
		}
		return String
	default:
		return Unknown
	}
}
func makeRange(n int) []any {
	idx := make([]any, n)
	for i := 0; i < n; i++ {
		idx[i] = i
	}
	return idx
}
func toString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", x)
	}
}
func subsetIndex(idx []any, indices []int) []any {
	out := []any{}
	for _, i := range indices {
		out = append(out, idx[i])
	}
	return out
}
func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case float64:
		return x, true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func sum(vals []float64) float64 {
	total := 0.0
	for _, v := range vals {
		total += v
	}
	return total
}

func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return math.NaN()
	}
	return sum(vals) / float64(len(vals))
}
func numericValues(data []any) []float64 {
	vals := []float64{}
	for _, v := range data {
		if f, ok := toFloat64(v); ok {
			vals = append(vals, f)
		}
	}
	return vals
}
