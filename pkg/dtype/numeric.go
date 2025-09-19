// pkg/dtype/numeric.go
package dtype

import (
	"fmt"
	"strconv"
)

type Int64 struct {
	BaseType
}

func (i *Int64) Zero() interface{} {
	return int64(0)
}

func (i *Int64) Convert(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return nil, fmt.Errorf("cannot convert %T to int64", value)
	}
}

type Float64 struct {
	BaseType
}

func (f *Float64) Zero() interface{} {
	return float64(0)
}

func (f *Float64) Convert(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case int64:
		return float64(v), nil
	case int:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return nil, fmt.Errorf("cannot convert %T to float64", value)
	}
}
