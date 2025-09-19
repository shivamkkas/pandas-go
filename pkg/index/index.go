package index

// Index represents the index interface for Series and DataFrame
type Index interface {
	Len() int
	Get(i int) any
	Locate(value any) (int, bool)
	Slice(start, end int) Index
	Copy() Index
	Name() string
	SetName(name string)
}
