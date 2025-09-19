// pkg/dataframe/dataframe.go
package dataframe

import (
	"fmt"
	"pandas/pkg/index"
	"pandas/pkg/series"
	"strings"
	"sync"
)

// DataFrame represents a two-dimensional data structure with labeled axes
type DataFrame struct {
	columns  map[string]*series.Series
	index    index.Index
	colOrder []string
	mutex    sync.RWMutex
}

// DataFrameOption represents options for DataFrame creation
type DataFrameOption func(*DataFrame)

func WithIndex(idx index.Index) DataFrameOption {
	return func(df *DataFrame) {
		df.index = idx
	}
}

func WithColumnOrder(order []string) DataFrameOption {
	return func(df *DataFrame) {
		df.colOrder = make([]string, len(order))
		copy(df.colOrder, order)
	}
}

// NewDataFrame creates a new DataFrame from a map of column name to data
func NewDataFrame(data map[string]*series.Series, options ...DataFrameOption) (*DataFrame, error) {
	df := &DataFrame{
		columns:  make(map[string]*series.Series),
		colOrder: make([]string, 0),
	}

	// Apply options
	for _, opt := range options {
		opt(df)
	}

	// Determine column order if not specified
	if len(df.colOrder) == 0 {
		for colName := range data {
			df.colOrder = append(df.colOrder, colName)
		}
	}

	// Determine the length (number of rows)
	maxLen := 0
	for _, values := range data {
		switch v := values.(type) {
		case []int64:
			if len(v) > maxLen {
				maxLen = len(v)
			}
		case []float64:
			if len(v) > maxLen {
				maxLen = len(v)
			}
		case []string:
			if len(v) > maxLen {
				maxLen = len(v)
			}
		case *series.Series:
			if v.Len() > maxLen {
				maxLen = v.Len()
			}
		}
	}

	// Create default index if not provided
	if df.index == nil {
		df.index = index.NewRangeIndex(0, maxLen, 1)
	}

	// Create series for each column
	for colName, values := range data {
		var s *series.Series
		var err error

		if ser, ok := values.(*series.Series); ok {
			s = ser.Copy()
		} else {
			s, err = series.NewSeries(values, series.WithName(colName), series.WithIndex(df.index))
			if err != nil {
				return nil, fmt.Errorf("error creating series for column %s: %v", colName, err)
			}
		}

		df.columns[colName] = s
	}

	return df, nil
}

// NewEmptyDataFrame creates an empty DataFrame with specified columns and index
func NewEmptyDataFrame(columnNames []string, idx index.Index) *DataFrame {
	df := &DataFrame{
		columns:  make(map[string]*series.Series),
		index:    idx,
		colOrder: make([]string, len(columnNames)),
	}

	copy(df.colOrder, columnNames)

	// Create empty series for each column
	for _, colName := range columnNames {
		emptyData := make([]interface{}, 0)
		s, _ := series.NewSeries(emptyData, series.WithName(colName), series.WithIndex(idx))
		df.columns[colName] = s
	}

	return df
}

// Basic accessors
func (df *DataFrame) Shape() (int, int) {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	return df.index.Len(), len(df.colOrder)
}

func (df *DataFrame) Columns() []string {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	result := make([]string, len(df.colOrder))
	copy(result, df.colOrder)
	return result
}

func (df *DataFrame) Index() index.Index {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	return df.index
}

func (df *DataFrame) Len() int {
	return df.index.Len()
}

// Column operations
func (df *DataFrame) GetColumn(name string) (*series.Series, bool) {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	s, exists := df.columns[name]
	if !exists {
		return nil, false
	}
	return s, true
}

func (df *DataFrame) SetColumn(name string, s *series.Series) error {
	df.mutex.Lock()
	defer df.mutex.Unlock()

	if s.Len() != df.index.Len() {
		return fmt.Errorf("series length %d does not match dataframe length %d", s.Len(), df.index.Len())
	}

	// Add to column order if it's a new column
	if _, exists := df.columns[name]; !exists {
		df.colOrder = append(df.colOrder, name)
	}

	df.columns[name] = s.Copy()
	return nil
}

func (df *DataFrame) DropColumn(name string) error {
	df.mutex.Lock()
	defer df.mutex.Unlock()

	if _, exists := df.columns[name]; !exists {
		return fmt.Errorf("column %s does not exist", name)
	}

	delete(df.columns, name)

	// Remove from column order
	for i, col := range df.colOrder {
		if col == name {
			df.colOrder = append(df.colOrder[:i], df.colOrder[i+1:]...)
			break
		}
	}

	return nil
}

// Selection operations
func (df *DataFrame) Select(columns ...string) (*DataFrame, error) {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	newData := make(map[string]*series.Series)

	for _, colName := range columns {
		if s, exists := df.columns[colName]; exists {
			newData[colName] = s
		} else {
			return nil, fmt.Errorf("column %s does not exist", colName)
		}
	}

	return NewDataFrame(newData, WithIndex(df.index), WithColumnOrder(columns))
}

func (df *DataFrame) SelectByMask(mask []bool) (*DataFrame, error) {
	if len(mask) != df.Len() {
		return nil, fmt.Errorf("mask length %d does not match dataframe length %d", len(mask), df.Len())
	}

	df.mutex.RLock()
	defer df.mutex.RUnlock()

	// Count true values for new index
	count := 0
	for _, include := range mask {
		if include {
			count++
		}
	}

	// Create new index
	newIndex := index.NewRangeIndex(0, count, 1)

	// Filter each column
	newData := make(map[string]*series.Series)
	for _, colName := range df.colOrder {
		s := df.columns[colName]
		filteredArray := s.GetData().Filter(mask)
		// filteredArray

		// Create new series with filtered data
		newSeries := &series.Series{
			Data:  filteredArray,
			Index: newIndex,
			Name:  s.GetName(),
		}
		newData[colName] = newSeries
	}

	return NewDataFrame(newData, WithIndex(newIndex), WithColumnOrder(df.colOrder))
}

func (df *DataFrame) Head(n int) *DataFrame {
	length := df.Len()
	if n > length {
		n = length
	}
	return df.Iloc(0, n)
}

func (df *DataFrame) Tail(n int) *DataFrame {
	length := df.Len()
	if n > length {
		n = length
	}
	return df.Iloc(length-n, length)
}

func (df *DataFrame) Iloc(start, end int) *DataFrame {
	if start < 0 || end > df.Len() || start > end {
		return nil
	}

	df.mutex.RLock()
	defer df.mutex.RUnlock()

	newIndex := df.index.Slice(start, end)
	newData := make(map[string]*series.Series)

	for _, colName := range df.colOrder {
		s := df.columns[colName]
		slicedSeries := s.Slice(start, end)
		newData[colName] = slicedSeries
	}

	return &DataFrame{
		columns:  newData,
		index:    newIndex,
		colOrder: df.colOrder,
	}
}

// Row operations
func (df *DataFrame) GetRow(i int) (map[string]interface{}, error) {
	if i < 0 || i >= df.Len() {
		return nil, fmt.Errorf("row index %d out of bounds", i)
	}

	df.mutex.RLock()
	defer df.mutex.RUnlock()

	row := make(map[string]interface{})
	for _, colName := range df.colOrder {
		s := df.columns[colName]
		row[colName] = s.Get(i)
	}

	return row, nil
}

func (df *DataFrame) SetRow(i int, data map[string]interface{}) error {
	if i < 0 || i >= df.Len() {
		return fmt.Errorf("row index %d out of bounds", i)
	}

	df.mutex.Lock()
	defer df.mutex.Unlock()

	for colName, value := range data {
		if s, exists := df.columns[colName]; exists {
			if err := s.Set(i, value); err != nil {
				return fmt.Errorf("error setting value in column %s: %v", colName, err)
			}
		} else {
			return fmt.Errorf("column %s does not exist", colName)
		}
	}

	return nil
}

func (df *DataFrame) AppendRow(data map[string]any) error {
	df.mutex.Lock()
	defer df.mutex.Unlock()

	// 1. Validate and fill missing columns
	for _, colName := range df.colOrder {
		if _, exists := data[colName]; !exists {
			data[colName] = nil
		}
	}

	// 2. Validate extra keys
	for key := range data {
		if _, exists := df.columns[key]; !exists {
			return fmt.Errorf("unknown column: %s", key)
		}
	}

	// 3. Append values to each column
	for colName, s := range df.columns {
		value := data[colName]
		if err := s.Append(value); err != nil {
			return fmt.Errorf("error appending to column %s: %v", colName, err)
		}
	}

	// 4. Append to index (instead of replacing it)
	if df.index != nil {
		switch idx := df.index.(type) {
		case *index.RangeIndex:
			df.index = index.NewRangeIndex(idx.Start, idx.Stop+1, idx.Step)
		case *index.StringIndex:
			newLabel := fmt.Sprintf("%d", idx.Len())
			df.index = idx.Append(newLabel)
		default:
			// fallback: just rebuild a simple RangeIndex
			df.index = index.NewRangeIndex(0, df.index.Len()+1, 1)
		}
	} else {
		// if no index exists, create a default one
		df.index = index.NewRangeIndex(0, 1, 1)
	}

	return nil
}

// Concatenation and merging
func (df *DataFrame) Concat(other *DataFrame, axis int) (*DataFrame, error) {
	if axis == 0 { // Vertical concatenation (rows)
		return df.concatRows(other)
	} else if axis == 1 { // Horizontal concatenation (columns)
		return df.concatColumns(other)
	}
	return nil, fmt.Errorf("axis must be 0 (rows) or 1 (columns)")
}

func (df *DataFrame) concatRows(other *DataFrame) (*DataFrame, error) {
	// Check if columns match
	if len(df.colOrder) != len(other.colOrder) {
		return nil, fmt.Errorf("column count mismatch")
	}

	for i, col := range df.colOrder {
		if col != other.colOrder[i] {
			return nil, fmt.Errorf("column mismatch: %s vs %s", col, other.colOrder[i])
		}
	}

	df.mutex.RLock()
	other.mutex.RLock()
	defer df.mutex.RUnlock()
	defer other.mutex.RUnlock()

	// Create new index
	newLen := df.Len() + other.Len()
	newIndex := index.NewRangeIndex(0, newLen, 1)

	// Concatenate each column
	newData := make(map[string]*series.Series)
	for _, colName := range df.colOrder {
		dfSeries := df.columns[colName]
		otherSeries := other.columns[colName]

		// Extend the first series with the second
		concatenated := dfSeries.Copy()
		if err := concatenated.GetData().Extend(otherSeries.GetData()); err != nil {
			return nil, fmt.Errorf("error concatenating column %s: %v", colName, err)
		}

		newData[colName] = concatenated
	}

	return NewDataFrame(newData, WithIndex(newIndex), WithColumnOrder(df.colOrder))
}

func (df *DataFrame) concatColumns(other *DataFrame) (*DataFrame, error) {
	if df.Len() != other.Len() {
		return nil, fmt.Errorf("row count mismatch: %d vs %d", df.Len(), other.Len())
	}

	df.mutex.RLock()
	other.mutex.RLock()
	defer df.mutex.RUnlock()
	defer other.mutex.RUnlock()

	// Combine column data
	newData := make(map[string]*series.Series)
	newColOrder := make([]string, 0)

	// Add columns from first DataFrame
	for _, colName := range df.colOrder {
		newData[colName] = df.columns[colName]
		newColOrder = append(newColOrder, colName)
	}

	// Add columns from second DataFrame
	for _, colName := range other.colOrder {
		if _, exists := newData[colName]; exists {
			return nil, fmt.Errorf("duplicate column name: %s", colName)
		}
		newData[colName] = other.columns[colName]
		newColOrder = append(newColOrder, colName)
	}

	return NewDataFrame(newData, WithIndex(df.index), WithColumnOrder(newColOrder))
}

// Copy creates a deep copy of the DataFrame
func (df *DataFrame) Copy() *DataFrame {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	newData := make(map[string]*series.Series)
	for _, colName := range df.colOrder {
		newData[colName] = df.columns[colName].Copy()
	}

	result, _ := NewDataFrame(newData, WithIndex(df.index.Copy()), WithColumnOrder(df.colOrder))
	return result
}

// Iteration support
type DataFrameIterator struct {
	df    *DataFrame
	index int
}

func (df *DataFrame) Iterator() *DataFrameIterator {
	return &DataFrameIterator{
		df:    df,
		index: 0,
	}
}

func (iter *DataFrameIterator) Next() bool {
	return iter.index < iter.df.Len()
}

func (iter *DataFrameIterator) Row() (map[string]interface{}, error) {
	if iter.index >= iter.df.Len() {
		return nil, fmt.Errorf("iterator exhausted")
	}

	row, err := iter.df.GetRow(iter.index)
	iter.index++
	return row, err
}

func (iter *DataFrameIterator) Reset() {
	iter.index = 0
}

// String representation
func (df *DataFrame) String() string {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	var result strings.Builder

	rows, cols := df.Shape()
	if rows == 0 {
		result.WriteString("Empty DataFrame\n")
		result.WriteString(fmt.Sprintf("Columns: %v\n", df.colOrder))
		result.WriteString(fmt.Sprintf("Index: %s", df.index.Name()))
		return result.String()
	}

	// Header with column names
	result.WriteString("   ")
	for _, colName := range df.colOrder {
		result.WriteString(fmt.Sprintf("%-12s", colName))
	}
	result.WriteString("\n")

	// Show first 5 and last 5 rows if more than 10 rows
	maxRows := 10
	showRows := rows
	if rows > maxRows {
		showRows = maxRows
	}

	for i := 0; i < showRows; i++ {
		var rowIdx int
		if rows > maxRows && i >= 5 {
			if i == 5 {
				result.WriteString("...\n")
			}
			rowIdx = rows - (showRows - i)
		} else {
			rowIdx = i
		}

		// Index label
		indexLabel := df.index.Get(rowIdx)
		result.WriteString(fmt.Sprintf("%-3v", indexLabel))

		// Column values
		for _, colName := range df.colOrder {
			s := df.columns[colName]
			value := s.Get(rowIdx)
			result.WriteString(fmt.Sprintf("%-12v", value))
		}
		result.WriteString("\n")
	}

	result.WriteString(fmt.Sprintf("\n[%d rows x %d columns]", rows, cols))
	return result.String()
}

// Info provides information about the DataFrame
func (df *DataFrame) Info() string {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	var result strings.Builder
	rows, cols := df.Shape()

	result.WriteString(fmt.Sprintf("DataFrame Info:\n"))
	result.WriteString(fmt.Sprintf("Shape: (%d, %d)\n", rows, cols))
	result.WriteString(fmt.Sprintf("Index: %s\n", df.index.Name()))
	result.WriteString("\nColumns:\n")

	for i, colName := range df.colOrder {
		s := df.columns[colName]
		nullCount := s.GetData().NullCount()
		nonNullCount := s.Len() - nullCount
		result.WriteString(fmt.Sprintf("%d   %-15s %d non-null   %s\n",
			i, colName, nonNullCount, s.DataType().Name()))
	}

	return result.String()
}

// Describe provides statistical summary
func (df *DataFrame) Describe() *DataFrame {
	df.mutex.RLock()
	defer df.mutex.RUnlock()

	stats := []string{"count", "mean", "std", "min", "25%", "50%", "75%", "max"}
	statsIndex := index.NewStringIndex(stats)

	result := NewEmptyDataFrame([]string{}, statsIndex)

	for _, colName := range df.colOrder {
		s := df.columns[colName]
		if s.DataType().IsNumeric() {
			colStats := df.calculateNumericStats(s)
			statsSeries, _ := series.NewSeries(colStats,
				series.WithName(colName),
				series.WithIndex(statsIndex))
			result.SetColumn(colName, statsSeries)
		}
	}

	return result
}

func (df *DataFrame) calculateNumericStats(s *series.Series) []float64 {
	// This is a simplified implementation
	// In a real implementation, you'd calculate actual statistics
	length := s.Len()
	nonNullCount := float64(length - s.GetData().NullCount())

	// Placeholder calculations - implement proper statistical functions
	return []float64{
		nonNullCount, // count
		0.0,          // mean - placeholder
		0.0,          // std - placeholder
		0.0,          // min - placeholder
		0.0,          // 25% - placeholder
		0.0,          // 50% - placeholder
		0.0,          // 75% - placeholder
		0.0,          // max - placeholder
	}
}
