package generator

import (
	"fmt"
	"strings"

	"github.com/joshjms/gotcfw/template"
	"github.com/joshjms/gotcfw/validator"
)

const linesMarker = "\x00lines:"

type Generator struct {
	fmt       []string
	labels    map[string]template.Template
	validator *validator.Validator
}

func NewGenerator(fmt []string) *Generator {
	return &Generator{fmt: fmt, labels: make(map[string]template.Template)}
}

func (g *Generator) AddLabel(label string, t template.Template) {
	g.labels[label] = t
}

// AttachValidator runs the given validator before generating output.
func (g *Generator) AttachValidator(v *validator.Validator) {
	g.validator = v
}

// Lines zips multiple array labels into one line per index.
func Lines(labels ...string) string {
	return linesMarker + strings.Join(labels, "\x00")
}

// Generate expands the format spec into output lines.
// Returns an error if an attached validator fails.
func (g *Generator) Generate() ([]string, error) {
	if g.validator != nil {
		if err := g.validator.Validate(); err != nil {
			return nil, err
		}
	}
	var result []string
	for _, line := range g.fmt {
		if strings.HasPrefix(line, linesMarker) {
			labelNames := strings.Split(line[len(linesMarker):], "\x00")
			columns := make([][]template.Template, len(labelNames))
			n := 0
			for i, name := range labelNames {
				columns[i] = g.labels[name].Elements()
				if i == 0 {
					n = len(columns[i])
				}
			}
			for i := range n {
				parts := make([]string, len(columns))
				for j, col := range columns {
					parts[j] = col[i].ValueString()
				}
				result = append(result, strings.Join(parts, " "))
			}
		} else {
			tokens := strings.Fields(line)
			if len(tokens) == 1 {
				if t, ok := g.labels[tokens[0]]; ok {
					elems := t.Elements()
					if len(elems) > 0 && elems[0].TrailingNewline() {
						for _, elem := range elems {
							result = append(result, elem.ValueString())
						}
						continue
					}
				}
			}
			parts := make([]string, len(tokens))
			for i, token := range tokens {
				if t, ok := g.labels[token]; ok {
					parts[i] = t.ValueString()
				} else {
					parts[i] = token
				}
			}
			result = append(result, strings.Join(parts, " "))
		}
	}
	return result, nil
}

// Print writes all generated lines to stdout. Panics on validation error.
func (g *Generator) Print() {
	lines, err := g.Generate()
	if err != nil {
		panic(err)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
}
