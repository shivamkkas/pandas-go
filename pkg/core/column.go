package core

import (
	"fmt"
)

type Column interface {
	Name() string
	TypeName() string
	Len() int
	At(i int) any
	Append(any) error
	Slice(start, end int) Column
	// optional: Copy() Column
}

type TypedColumn[T any] struct {
	name string
	data []T
	typ  string
}

func NewTypedColumn[T any](name string) *TypedColumn[T] {
	var z T
	return &TypedColumn[T]{name: name, data: make([]T, 0), typ: fmt.Sprintf("%T", z)}
}

func (c *TypedColumn[T]) Name() string     { return c.name }
func (c *TypedColumn[T]) TypeName() string { return c.typ }
func (c *TypedColumn[T]) Len() int         { return len(c.data) }
func (c *TypedColumn[T]) At(i int) any     { return c.data[i] }
func (c *TypedColumn[T]) Append(v any) error {
	val, ok := v.(T)
	if !ok {
		return fmt.Errorf("Append: value type mismatch for column %s: expected %s", c.name, c.typ)
	}
	c.data = append(c.data, val)
	return nil
}
func (c *TypedColumn[T]) Slice(start, end int) Column {
	if start < 0 {
		start = 0
	}
	if end > len(c.data) {
		end = len(c.data)
	}
	newCol := NewTypedColumn[T](c.name)
	newCol.data = append(newCol.data, c.data[start:end]...)
	return newCol
}
