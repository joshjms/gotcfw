package template

type Template interface {
	Label() string
	SetLabel(string)
	Print()
	TrailingNewline() bool
	ValueString() string
	Elements() []Template
}
