package template

import (
	"fmt"
	"strconv"
	"strings"
)

type Array[T Template] struct {
	l  string
	sz int64
	v  []T
}

func (a *Array[T]) Label() string {
	return a.l
}

func (a *Array[T]) SetLabel(l string) {
	a.l = l
}

func (a *Array[T]) ChildLabel(i int64) string {
	return a.l + "[" + strconv.FormatInt(i, 10) + "]"
}

func (a *Array[T]) Populate(n int64, newT func(i int64) T) {
	a.sz = n
	a.v = make([]T, n)
	for i := range a.v {
		a.v[i] = newT(int64(i))
		a.v[i].SetLabel(a.ChildLabel(int64(i)))
	}
}

func (a *Array[T]) ValueString() string {
	parts := make([]string, len(a.v))
	for i, elem := range a.v {
		parts[i] = elem.ValueString()
	}
	return strings.Join(parts, " ")
}

func (a *Array[T]) Elements() []Template {
	elems := make([]Template, len(a.v))
	for i, elem := range a.v {
		elems[i] = elem
	}
	return elems
}

func (a *Array[T]) TrailingNewline() bool { return true }

func (a *Array[T]) Print() {
	for i := range a.v {
		a.v[i].Print()
		if i != len(a.v)-1 && !a.v[i].TrailingNewline() {
			fmt.Printf(" ")
		}
	}
	if len(a.v) == 0 || !a.v[0].TrailingNewline() {
		fmt.Println()
	}
}
