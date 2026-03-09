package template

import (
	"fmt"
	"strconv"

	"github.com/joshjms/gotcfw/seed"
)

type Integer struct {
	l string
	v int64

	Min int64
	Max int64
}

func (t *Integer) Label() string {
	return t.l
}

func (t *Integer) SetLabel(l string) {
	t.l = l
}

func (t *Integer) Value() int64 {
	return t.v
}

func (t *Integer) SetValue(v int64) *Integer {
	t.v = v
	return t
}

func (t *Integer) Random() *Integer {
	t.v = t.Min + seed.Rand().Int63n(t.Max-t.Min+1)
	return t
}

func (t *Integer) ValueString() string   { return strconv.FormatInt(t.v, 10) }
func (t *Integer) Elements() []Template  { return []Template{t} }
func (t *Integer) TrailingNewline() bool { return false }

func (t *Integer) Print() {
	fmt.Printf("%s", t.Label())
}
