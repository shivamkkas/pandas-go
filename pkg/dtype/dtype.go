// pkg/dtype/dtype.go
package dtype

import (
	"reflect"
	"time"
)

// Type represents a data type in the pandas-like system
type Type interface {
	Name() string
	GoType() reflect.Type
	Size() int
	IsNumeric() bool
	IsString() bool
	IsDateTime() bool
	Zero() interface{}
	Convert(value interface{}) (any, error)
}

// BaseType implements common functionality for all data types
type BaseType struct {
	name     string
	goType   reflect.Type
	size     int
	numeric  bool
	string   bool
	datetime bool
}

func (bt *BaseType) Name() string         { return bt.name }
func (bt *BaseType) GoType() reflect.Type { return bt.goType }
func (bt *BaseType) Size() int            { return bt.size }
func (bt *BaseType) IsNumeric() bool      { return bt.numeric }
func (bt *BaseType) IsString() bool       { return bt.string }
func (bt *BaseType) IsDateTime() bool     { return bt.datetime }

// Predefined data types
var (
	Int64Type = &Int64{
		BaseType: BaseType{
			name: "int64", goType: reflect.TypeOf(int64(0)),
			size: 8, numeric: true,
		},
	}
	Float64Type = &Float64{
		BaseType: BaseType{
			name: "float64", goType: reflect.TypeOf(float64(0)),
			size: 8, numeric: true,
		},
	}
	StringType = &String{
		BaseType: BaseType{
			name: "string", goType: reflect.TypeOf(""),
			size: -1, string: true,
		},
	}
	DateTimeType = &DateTime{
		BaseType: BaseType{
			name: "datetime64", goType: reflect.TypeOf(time.Time{}),
			size: 8, datetime: true,
		},
	}
)
