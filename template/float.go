package template

import (
	"fmt"
	"strconv"

	"github.com/joshjms/gotcfw/seed"
)

// Float represents a random decimal number with configurable precision.
type Float struct {
	l    string
	v    float64
	Min  float64
	Max  float64
	Prec int // decimal places in ValueString output (default 6)
}

func (t *Float) Label() string      { return t.l }
func (t *Float) SetLabel(l string)  { t.l = l }
func (t *Float) TrailingNewline() bool { return false }
func (t *Float) Elements() []Template { return []Template{t} }

func (t *Float) Value() float64 { return t.v }

func (t *Float) SetValue(v float64) *Float {
	t.v = v
	return t
}

func (t *Float) Random() *Float {
	t.v = t.Min + seed.Rand().Float64()*(t.Max-t.Min)
	return t
}

func (t *Float) ValueString() string {
	prec := t.Prec
	if prec == 0 {
		prec = 6
	}
	return strconv.FormatFloat(t.v, 'f', prec, 64)
}

func (t *Float) Print() {
	fmt.Print(t.ValueString())
}
