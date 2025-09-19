// pkg/index/index.go
package index

type RangeIndex struct {
	start int
	stop  int
	step  int
	name  string
}

func NewRangeIndex(start, stop, step int) *RangeIndex {
	return &RangeIndex{
		start: start,
		stop:  stop,
		step:  step,
	}
}

func (ri *RangeIndex) Len() int {
	if ri.step == 0 {
		return 0
	}
	return (ri.stop - ri.start + ri.step - 1) / ri.step
}

func (ri *RangeIndex) Get(i int) any {
	if i < 0 || i >= ri.Len() {
		return nil
	}
	return ri.start + i*ri.step
}

func (ri *RangeIndex) Locate(value interface{}) (int, bool) {
	if v, ok := value.(int); ok {
		if ri.step == 0 || (v-ri.start)%ri.step != 0 {
			return -1, false
		}
		idx := (v - ri.start) / ri.step
		if idx >= 0 && idx < ri.Len() {
			return idx, true
		}
	}
	return -1, false
}

func (ri *RangeIndex) Slice(start, end int) Index {
	length := ri.Len()
	if start < 0 || end > length || start > end {
		return nil
	}

	return &RangeIndex{
		start: ri.start + start*ri.step,
		stop:  ri.start + end*ri.step,
		step:  ri.step,
		name:  ri.name,
	}
}

func (ri *RangeIndex) Copy() Index {
	return &RangeIndex{
		start: ri.start,
		stop:  ri.stop,
		step:  ri.step,
		name:  ri.name,
	}
}

func (ri *RangeIndex) Name() string {
	return ri.name
}

func (ri *RangeIndex) SetName(name string) {
	ri.name = name
}
