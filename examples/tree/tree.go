package main

import (
	"log"

	"github.com/joshjms/gotcfw/constraint/graph"
	"github.com/joshjms/gotcfw/generator"
	"github.com/joshjms/gotcfw/template"
)

func main() {
	N := &template.Integer{Min: 2, Max: 10}
	N.SetLabel("N")
	N.Random()

	U := &template.Array[*template.Integer]{}
	V := &template.Array[*template.Integer]{}
	U.SetLabel("U")
	V.SetLabel("V")

	if err := graph.Tree(U, V, N.Value()); err != nil {
		log.Fatal(err)
	}

	g := generator.NewGenerator([]string{
		"N",
		generator.Lines("U", "V"),
	})
	g.AddLabel("N", N)
	g.AddLabel("U", U)
	g.AddLabel("V", V)

	out, err := g.Generate()
	if err != nil {
		log.Fatal(err)
	}
	for _, line := range out {
		println(line)
	}
}
