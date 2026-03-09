package template

import (
	"fmt"
	"strings"

	"github.com/joshjms/gotcfw/seed"
)

const defaultAlphabet = "abcdefghijklmnopqrstuvwxyz"

// String represents a random string with configurable length and alphabet.
type String struct {
	l        string
	v        string
	MinLen   int64
	MaxLen   int64
	Alphabet string // characters to sample from (default: a-z)
}

func (t *String) Label() string       { return t.l }
func (t *String) SetLabel(l string)   { t.l = l }
func (t *String) TrailingNewline() bool { return false }
func (t *String) Elements() []Template  { return []Template{t} }

func (t *String) Value() string { return t.v }

func (t *String) SetValue(v string) *String {
	t.v = v
	return t
}

func (t *String) Random() *String {
	r := seed.Rand()
	alphabet := t.Alphabet
	if alphabet == "" {
		alphabet = defaultAlphabet
	}
	length := t.MinLen + r.Int63n(t.MaxLen-t.MinLen+1)
	var sb strings.Builder
	sb.Grow(int(length))
	for range length {
		sb.WriteByte(alphabet[r.Intn(len(alphabet))])
	}
	t.v = sb.String()
	return t
}

func (t *String) ValueString() string { return t.v }

func (t *String) Print() {
	fmt.Print(t.v)
}
