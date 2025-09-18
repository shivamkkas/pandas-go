package main

import (
	"fmt"
	"pandas/pkg/io"
)

func main() {
	// Read CSV file
	df, err := io.ReadCSV("test.csv")
	if err != nil {
		panic(err)
	}

	// Show basic info
	rows, cols := df.Shape()
	fmt.Printf("DataFrame shape: %d rows, %d columns\n", rows, cols)

	// Get descriptive statistics
	// desc := df.Describe()
	fmt.Println(df.Head())

	// Filter data
	// filtered := df.Filter(map[string]interface{}{
	// 	"age": func(x interface{}) bool { return x.(int) > 30 },
	// })

	// // Group by and aggregate
	// grouped := df.GroupBy([]string{"department"})
	// result := grouped.Aggregate(map[string]string{
	// 	"salary": "mean",
	// 	"age":    "max",
	// })
}

// func main() {
// 	// Construct from rows
// 	df1 := core.NewDataFrame(
// 		[]string{"Name", "Age", "Score"},
// 		[][]any{
// 			{"Alice", 25, 80.5},
// 			{"Bob", 30, 90.2},
// 		},
// 	)
// 	fmt.Println("DataFrame from rows:")
// 	fmt.Println(df1)

// 	// Construct from map
// 	df2 := core.NewDataFrameFromMap(map[string]any{
// 		"Name":  []any{"Alice", "Bob"},
// 		"Age":   []any{25, 30},
// 		"Score": []any{80.5, 90.2},
// 	})
// 	fmt.Println("DataFrame from map:")
// 	fmt.Println(df2)
// }
