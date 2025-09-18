package io

import (
	"io"
	"pandas/pkg/core"
)

// Reader interface for different file formats
type Reader interface {
	Read(filename string) (*core.DataFrame, error)
	ReadFromReader(r io.Reader) (*core.DataFrame, error)
}

// Writer interface for different file formats
type Writer interface {
	Write(df *core.DataFrame, filename string) error
	WriteToWriter(df *core.DataFrame, w io.Writer) error
}

// IOOptions contains common options for reading/writing
type IOOptions struct {
	HasHeader   bool
	Separator   rune
	NullValues  []string
	DateFormat  string
	Compression string
	SheetName   string
	ChunkSize   int
	BatchSize   int
}

// DefaultIOOptions returns default options
func DefaultIOOptions() IOOptions {
	return IOOptions{
		HasHeader:   true,
		Separator:   ',',
		NullValues:  []string{"", "NA", "null", "NULL", "NaN"},
		DateFormat:  "2006-01-02",
		Compression: "none",
		SheetName:   "Sheet1",
		ChunkSize:   1000,
		BatchSize:   100,
	}
}
