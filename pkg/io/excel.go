package io

import (
	"fmt"
	"pandas/pkg/core"
	"strconv"

	"github.com/xuri/excelize/v2"
)

// ExcelReader implements Reader for Excel files
type ExcelReader struct {
	Options IOOptions
}

// ExcelWriter implements Writer for Excel files
type ExcelWriter struct {
	Options IOOptions
}

// NewExcelReader creates a new Excel reader
func NewExcelReader(options IOOptions) *ExcelReader {
	return &ExcelReader{Options: options}
}

// NewExcelWriter creates a new Excel writer
func NewExcelWriter(options IOOptions) *ExcelWriter {
	return &ExcelWriter{Options: options}
}

// Read Excel file into DataFrame
func (er *ExcelReader) Read(filename string) (*core.DataFrame, error) {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	// Get sheet name
	sheetName := er.Options.SheetName
	if sheetName == "" {
		sheetName = f.GetSheetName(0)
		if sheetName == "" {
			return nil, fmt.Errorf("no sheets found in Excel file")
		}
	}

	// Get all rows
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to get rows from sheet: %w", err)
	}

	if len(rows) == 0 {
		return &core.DataFrame{}, nil
	}

	// Determine column names
	var columns []string
	startRow := 0
	if er.Options.HasHeader {
		columns = rows[0]
		startRow = 1
	} else {
		columns = make([]string, len(rows[0]))
		for i := range rows[0] {
			columns[i] = fmt.Sprintf("column_%d", i)
		}
	}

	// Create data map
	data := make(map[string][]interface{})
	for _, col := range columns {
		data[col] = make([]interface{}, len(rows)-startRow)
	}

	index := make([]interface{}, len(rows)-startRow)

	// Parse data
	for i, row := range rows[startRow:] {
		index[i] = i
		for j, cell := range row {
			if j >= len(columns) {
				continue
			}
			colName := columns[j]
			parsedValue := er.parseCellValue(cell)
			data[colName][i] = parsedValue
		}
	}

	// Create series
	seriesMap := make(map[string]core.Series)
	for col, values := range data {
		seriesMap[col] = core.NewSeries(col, values, er.inferDataType(values))
	}

	return &core.DataFrame{
		Columns: columns,
		Data:    seriesMap,
		Index:   index,
	}, nil
}

// Write DataFrame to Excel file
func (ew *ExcelWriter) Write(df *core.DataFrame, filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := ew.Options.SheetName
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	// Write header
	if ew.Options.HasHeader {
		for j, col := range df.Columns {
			cell, _ := excelize.CoordinatesToCellName(j+1, 1)
			f.SetCellValue(sheetName, cell, col)
		}
	}

	// Write data
	startRow := 1
	if ew.Options.HasHeader {
		startRow = 2
	}

	for i := 0; i < len(df.Index); i++ {
		for j, col := range df.Columns {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+startRow)
			if series, exists := df.Data[col]; exists && i < len(series.Data) {
				f.SetCellValue(sheetName, cell, series.Data[i])
			}
		}
	}

	f.SetActiveSheet(index)
	return f.SaveAs(filename)
}

func (er *ExcelReader) parseCellValue(value string) interface{} {
	// Try parsing as number
	if num, err := strconv.ParseFloat(value, 64); err == nil {
		return num
	}

	// Try parsing as bool
	if boolVal, err := strconv.ParseBool(value); err == nil {
		return boolVal
	}

	// Return as string
	return value
}

func (er *ExcelReader) inferDataType(values []interface{}) core.DataType {
	// Similar to CSV implementation
	if len(values) == 0 {
		return core.String
	}

	hasInt := true
	hasFloat := true
	hasBool := true

	for _, val := range values {
		if val == nil {
			continue
		}
		switch val.(type) {
		case int, int64:
			hasFloat = false
			hasBool = false
		case float64:
			hasInt = false
			hasBool = false
		case bool:
			hasInt = false
			hasFloat = false
		case string:
			return core.String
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
	return core.String
}

// ReadExcel convenience function
func ReadExcel(filename string, options ...IOOptions) (*core.DataFrame, error) {
	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	reader := NewExcelReader(opts)
	return reader.Read(filename)
}

// ToExcel convenience function
func ToExcel(df *core.DataFrame, filename string, options ...IOOptions) error {
	opts := DefaultIOOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	writer := NewExcelWriter(opts)
	return writer.Write(df, filename)
}
