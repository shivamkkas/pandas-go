package io

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"pandas/pkg/core"
	"strconv"
	"strings"
)

// CSVReader implements Reader for CSV files
type CSVReader struct {
	Options IOOptions
}

// CSVWriter implements Writer for CSV files
type CSVWriter struct {
	Options IOOptions
}

// NewCSVReader creates a new CSV reader with options
func NewCSVReader(options IOOptions) *CSVReader {
	return &CSVReader{Options: options}
}

// NewCSVWriter creates a new CSV writer with options
func NewCSVWriter(options IOOptions) *CSVWriter {
	return &CSVWriter{Options: options}
}

// Read CSV file into DataFrame
func (cr *CSVReader) Read(filename string) (*core.DataFrame, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	return cr.ReadFromReader(file)
}

// ReadFromReader reads CSV from io.Reader
func (cr *CSVReader) ReadFromReader(r io.Reader) (*core.DataFrame, error) {
	reader := csv.NewReader(r)
	reader.Comma = cr.Options.Separator
	reader.FieldsPerRecord = -1 // Allow variable number of fields

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return &core.DataFrame{}, nil
	}

	// Determine column names
	var columns []string
	startRow := 0
	if cr.Options.HasHeader && len(records) > 0 {
		columns = records[0]
		startRow = 1
	} else {
		columns = make([]string, len(records[0]))
		for i := range records[0] {
			columns[i] = fmt.Sprintf("column_%d", i)
		}
	}

	// Create data map
	data := make(map[string][]interface{})
	for _, col := range columns {
		data[col] = make([]interface{}, len(records)-startRow)
	}

	index := make([]interface{}, len(records)-startRow)

	// Parse data
	for i, record := range records[startRow:] {
		index[i] = i
		for j, value := range record {
			if j >= len(columns) {
				continue // Skip extra columns
			}
			colName := columns[j]
			parsedValue := cr.parseValue(value)
			data[colName][i] = parsedValue
		}
	}

	// Create series for each column
	seriesMap := make(map[string]core.Series)
	for col, values := range data {
		seriesMap[col] = core.NewSeries(col, values, cr.inferDataType(values))
	}

	return &core.DataFrame{
		Columns: columns,
		Data:    seriesMap,
		Index:   index,
	}, nil
}

// Write DataFrame to CSV file
func (cw *CSVWriter) Write(df *core.DataFrame, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	return cw.WriteToWriter(df, file)
}

// WriteToWriter writes DataFrame to io.Writer
func (cw *CSVWriter) WriteToWriter(df *core.DataFrame, w io.Writer) error {
	writer := csv.NewWriter(w)
	writer.Comma = cw.Options.Separator
	defer writer.Flush()

	// Write header
	if cw.Options.HasHeader {
		if err := writer.Write(df.Columns); err != nil {
			return fmt.Errorf("failed to write header: %w", err)
		}
	}

	// Write data rows
	for i := 0; i < len(df.Index); i++ {
		record := make([]string, len(df.Columns))
		for j, col := range df.Columns {
			series, exists := df.Data[col]
			if !exists || i >= len(series.Data) {
				record[j] = ""
				continue
			}
			record[j] = cw.formatValue(series.Data[i])
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}

// parseValue converts string to appropriate type
func (cr *CSVReader) parseValue(value string) interface{} {
	// Check for null values
	for _, nullVal := range cr.Options.NullValues {
		if value == nullVal {
			return nil
		}
	}

	// Try parsing as int
	if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
		return intVal
	}

	// Try parsing as float
	if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
		return floatVal
	}

	// Try parsing as bool
	if boolVal, err := strconv.ParseBool(value); err == nil {
		return boolVal
	}

	// Return as string
	return strings.TrimSpace(value)
}

// formatValue converts interface{} to string
func (cw *CSVWriter) formatValue(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprintf("%v", value)
}

// inferDataType infers data type from values
func (cr *CSVReader) inferDataType(values []interface{}) core.DataType {
	if len(values) == 0 {
		return core.String
	}

	// Check types
	hasInt := true
	hasFloat := true
	hasBool := true
	hasString := false

	for _, val := range values {
		if val == nil {
			continue
		}
		switch val.(type) {
		case int, int64, int32, int16, int8:
			hasFloat = false
			hasBool = false
		case float64, float32:
			hasInt = false
			hasBool = false
		case bool:
			hasInt = false
			hasFloat = false
		case string:
			hasInt = false
			hasFloat = false
			hasBool = false
			hasString = true
		}
	}

	if hasInt {
		return core.Integer
	}
	if hasFloat {
		return core.Float
	}
	if hasBool {
		return core.Boolean
	}
	if hasString {
		return core.String
	}
	return core.String
}

// ReadCSV convenience function
func ReadCSV(filename string, options ...IOOptions) (*core.DataFrame, error) {
	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	reader := NewCSVReader(opts)
	return reader.Read(filename)
}

// ToCSV convenience function
func ToCSV(df *core.DataFrame, filename string, options ...IOOptions) error {
	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	writer := NewCSVWriter(opts)
	return writer.Write(df, filename)
}
