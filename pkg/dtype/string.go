// pkg/dtype/string.go
package dtype

import "fmt"

type String struct {
	BaseType
}

func (s *String) Zero() interface{} {
	return ""
}

func (s *String) Convert(value interface{}) (interface{}, error) {
	return fmt.Sprintf("%v", value), nil
}
