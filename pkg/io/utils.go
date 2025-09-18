package io

import (
	"fmt"
	"os"
	"pandas/pkg/core"
	"path/filepath"
	"strings"
)

// FileFormat represents supported file formats
type FileFormat string

const (
	FormatCSV     FileFormat = "csv"
	FormatJSON    FileFormat = "json"
	FormatExcel   FileFormat = "excel"
	FormatParquet FileFormat = "parquet"
)

// DetectFormat detects file format from extension
func DetectFormat(filename string) (FileFormat, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".csv", ".tsv", ".txt":
		return FormatCSV, nil
	case ".json", ".jsonl":
		return FormatJSON, nil
	case ".xlsx", ".xls":
		return FormatExcel, nil
	case ".parquet", ".pq":
		return FormatParquet, nil
	default:
		return "", fmt.Errorf("unsupported file format: %s", ext)
	}
}

// ReadFile automatically detects format and reads file
func ReadFile(filename string, options ...IOOptions) (*core.DataFrame, error) {
	format, err := DetectFormat(filename)
	if err != nil {
		return nil, err
	}

	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}

	switch format {
	case FormatCSV:
		return ReadCSV(filename, opts)
	case FormatJSON:
		return ReadJSON(filename, opts)
	case FormatExcel:
		return ReadExcel(filename, opts)
	case FormatParquet:
		return ReadParquet(filename, opts)
	default:
		return nil, fmt.Errorf("format not implemented: %s", format)
	}
}

// ToFile automatically detects format and writes file
func ToFile(df *core.DataFrame, filename string, options ...IOOptions) error {
	format, err := DetectFormat(filename)
	if err != nil {
		return err
	}

	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}

	switch format {
	case FormatCSV:
		return ToCSV(df, filename, opts)
	case FormatJSON:
		return ToJSON(df, filename, opts)
	case FormatExcel:
		return ToExcel(df, filename, opts)
	case FormatParquet:
		return ToParquet(df, filename, opts)
	default:
		return fmt.Errorf("format not implemented: %s", format)
	}
}

// FileExists checks if a file exists
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

// CreateDirIfNotExists creates directory if it doesn't exist
func CreateDirIfNotExists(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, 0755)
	}
	return nil
}
