package io

import "pandas/pkg/core"

type JsonReader struct {
	Options IOOptions
}

func (j *JsonReader) Read(filename string) (*core.DataFrame, error) {
	panic("unimplemented")
}

// ExcelWriter implements Writer for Excel files
type JsonWriter struct {
	Options IOOptions
}

// NewExcelReader creates a new Excel reader
func NewJsonReader(options IOOptions) *JsonReader {
	return &JsonReader{Options: options}
}
func ReadJSON(filename string, options ...IOOptions) (*core.DataFrame, error) {
	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	reader := NewJsonReader(opts)
	return reader.Read(filename)
}
func ToJSON(df *core.DataFrame, filename string, opts IOOptions) error {
	panic("unimplemented")
}
