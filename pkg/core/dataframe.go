package core

import (
	"fmt"
)

// DataFrame represents the main data structure
type DataFrame struct {
	Columns []string
	Data    map[string]Series
	Index   []any
}

// NewDataFrame creates a new DataFrame
// NewDataFrameFromMap creates a DataFrame from a column-oriented map:
// Example:
//
//	df := NewDataFrameFromMap(map[string]any{
//	    "Name": []any{"Alice", "Bob"},
//	    "Age":  []any{25, 30},
//	})
func NewDataFrameFromMap(data map[string]any) *DataFrame {
	df := &DataFrame{
		Columns: make([]string, 0, len(data)),
		Data:    make(map[string]Series),
		Index:   []any{},
	}

	// Determine number of rows from first column
	var numRows int
	for _, colData := range data {
		if arr, ok := colData.([]any); ok {
			numRows = len(arr)
			break
		}
	}
	df.Index = makeRange(numRows)

	// Build Series for each column
	for col, raw := range data {
		arr, ok := raw.([]any)
		if !ok {
			panic(fmt.Sprintf("column %s must be []any, got %T", col, raw))
		}
		df.Columns = append(df.Columns, col)
		df.Data[col] = Series{
			Name:     col,
			Data:     arr,
			DataType: inferType(arr),
		}
	}

	return df
}

// NewDataFrame creates a DataFrame from row-oriented data
func NewDataFrame(columns []string, rows [][]any) *DataFrame {
	data := make(map[string]Series)
	for j, col := range columns {
		colData := make([]any, 0, len(rows))
		for _, row := range rows {
			if j < len(row) {
				colData = append(colData, row[j])
			} else {
				colData = append(colData, nil)
			}
		}
		data[col] = Series{
			Name:     col,
			Data:     colData,
			DataType: inferType(colData),
		}
	}

	return &DataFrame{
		Columns: columns,
		Data:    data,
		Index:   makeRange(len(rows)),
	}
}

// Shape returns the dimensions of the DataFrame
func (df *DataFrame) Shape() (int, int) {
	if len(df.Columns) == 0 {
		return 0, 0
	}
	return len(df.Data[df.Columns[0]].Data), len(df.Columns)
}

// Head returns the first n rows
func (df *DataFrame) Head(n ...int) *DataFrame {
	rows, _ := df.Shape()

	count := 4
	if len(n) > 0 {
		count = n[0]
	}

	if count > rows {
		count = rows
	}

	newData := make(map[string]Series)
	for _, col := range df.Columns {
		newData[col] = Series{
			Name:     col,
			Data:     df.Data[col].Data[:count],
			DataType: df.Data[col].DataType,
		}
	}

	return &DataFrame{
		Columns: df.Columns,
		Data:    newData,
		Index:   df.Index[:count],
	}
}

func (df *DataFrame) Tail(n ...int) *DataFrame {
	count := 4
	rows, _ := df.Shape()
	if len(n) > 0 {
		count = n[0]
	}

	if count > rows {
		count = rows
	}
	start := rows - count
	newData := make(map[string]Series)
	for _, col := range df.Columns {
		newData[col] = Series{
			Name:     col,
			Data:     df.Data[col].Data[start:],
			DataType: df.Data[col].DataType,
		}
	}
	return &DataFrame{Columns: df.Columns, Data: newData, Index: df.Index[start:]}
}
func (df *DataFrame) Select(cols ...string) *DataFrame {
	newData := make(map[string]Series)
	for _, c := range cols {
		if s, ok := df.Data[c]; ok {
			newData[c] = s
		}
	}
	return &DataFrame{Columns: cols, Data: newData, Index: df.Index}
}
func (df *DataFrame) Filter(pred func(row map[string]any) bool) *DataFrame {
	// _, cols := df.Shape()
	filteredIdx := []int{}

	for i := range df.Index {
		row := make(map[string]any)
		for _, col := range df.Columns {
			row[col] = df.Data[col].Data[i]
		}
		if pred(row) {
			filteredIdx = append(filteredIdx, i)
		}
	}

	newData := make(map[string]Series)
	for _, col := range df.Columns {
		oldSeries := df.Data[col]
		newSeries := Series{Name: col, DataType: oldSeries.DataType}
		for _, idx := range filteredIdx {
			newSeries.Data = append(newSeries.Data, oldSeries.Data[idx])
		}
		newData[col] = newSeries
	}

	return &DataFrame{Columns: df.Columns, Data: newData, Index: subsetIndex(df.Index, filteredIdx)}
}
func (df *DataFrame) Agg(aggType string) map[string]float64 {
	result := make(map[string]float64)
	for _, col := range df.Columns {
		vals := []float64{}
		for _, v := range df.Data[col].Data {
			if f, ok := toFloat64(v); ok {
				vals = append(vals, f)
			}
		}
		switch aggType {
		case "sum":
			result[col] = sum(vals)
		case "mean":
			result[col] = mean(vals)
		case "count":
			result[col] = float64(len(vals))
		}
	}
	return result
}

// String returns a human-readable tabular representation of the DataFrame
func (df *DataFrame) String() string {
	out := ""
	for i, col := range df.Columns {
		if i > 0 {
			out += "\t"
		}
		out += col
	}
	out += "\n"

	rows, _ := df.Shape()
	max := rows
	if max > 10 {
		max = 10
	}

	for i := 0; i < max; i++ {
		for j, col := range df.Columns {
			if j > 0 {
				out += "\t"
			}
			out += toString(df.Data[col].Data[i])
		}
		out += "\n"
	}
	if rows > max {
		out += fmt.Sprintf("... (%d rows total)\n", rows)
	}
	return out
}
func (df *DataFrame) Describe() *DataFrame {
	summaryCols := []string{"count", "mean", "std", "min", "median", "max", "sum"}
	resultData := make(map[string]Series)

	// Iterate over each column and compute its Series.Describe()
	for _, col := range df.Columns {
		s := df.Data[col]
		desc := s.Describe()

		// Create a slice of results for this column in the same order as summaryCols
		colSummary := make([]any, len(summaryCols))
		for i, stat := range summaryCols {
			if val, ok := desc[stat]; ok {
				colSummary[i] = val
			} else {
				colSummary[i] = nil // for non-numeric columns
			}
		}

		resultData[col] = Series{
			Name:     col,
			Data:     colSummary,
			DataType: Float,
		}
	}

	return &DataFrame{
		Columns: df.Columns,
		Data:    resultData,
		Index:   toAnySlice(summaryCols), // row index = ["count", "mean", ...]
	}
}

// helper to convert []string to []any
func toAnySlice(strs []string) []any {
	out := make([]any, len(strs))
	for i, s := range strs {
		out[i] = s
	}
	return out
}

// func (df *DataFrame) Column(name string) (Column, error) {
// 	i, ok := df.colmap[name]
// 	if !ok {
// 		return nil, errors.New("no such column")
// 	}
// 	return df.cols[i], nil
// }
