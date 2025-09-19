package stats

import "pandas/pkg/core"

// DescriptiveStats provides statistical summary
type DescriptiveStats struct {
	Count     int
	Mean      float64
	StdDev    float64
	Min       float64
	Max       float64
	Quartiles [5]float64 // Q0, Q1, Q2, Q3, Q4
}

// Correlation calculates correlation between two series
func Correlation(s1, s2 core.Series) float64 {
	// Implementation
	return 0.0
}
