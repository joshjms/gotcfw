// Generates three separate graph structures for N nodes:
//   - A random labeled tree (N-1 edges)
//   - A random simple undirected graph (M edges, no self-loops or duplicates)
//   - A random DAG (M edges, all directed from lower to higher node)
//
// Output format:
//
//	N M
//	<tree edges, one per line>
//	---
//	<graph edges, one per line>
//	---
//	<DAG edges, one per line>
package main

import (
	"log"

	"github.com/joshjms/gotcfw/constraint/graph"
	"github.com/joshjms/gotcfw/generator"
	"github.com/joshjms/gotcfw/seed"
	"github.com/joshjms/gotcfw/template"
)

func main() {
	seed.Seed(7)

	N := &template.Integer{Min: 5, Max: 8}
	M := &template.Integer{Min: 4, Max: 8}
	N.SetLabel("N")
	M.SetLabel("M")
	N.Random()
	M.Random()

	TU, TV := &template.Array[*template.Integer]{}, &template.Array[*template.Integer]{}
	TU.SetLabel("TU")
	TV.SetLabel("TV")
	if err := graph.Tree(TU, TV, N.Value()); err != nil {
		log.Fatal(err)
	}

	GU, GV := &template.Array[*template.Integer]{}, &template.Array[*template.Integer]{}
	GU.SetLabel("GU")
	GV.SetLabel("GV")
	if err := graph.Graph(GU, GV, N.Value(), M.Value(), true); err != nil {
		log.Fatal(err)
	}

	DU, DV := &template.Array[*template.Integer]{}, &template.Array[*template.Integer]{}
	DU.SetLabel("DU")
	DV.SetLabel("DV")
	if err := graph.DAG(DU, DV, N.Value(), M.Value(), true); err != nil {
		log.Fatal(err)
	}

	g := generator.NewGenerator([]string{
		"N M",
		generator.Lines("TU", "TV"),
		"---",
		generator.Lines("GU", "GV"),
		"---",
		generator.Lines("DU", "DV"),
	})
	g.AddLabel("N", N)
	g.AddLabel("M", M)
	g.AddLabel("TU", TU)
	g.AddLabel("TV", TV)
	g.AddLabel("GU", GU)
	g.AddLabel("GV", GV)
	g.AddLabel("DU", DU)
	g.AddLabel("DV", DV)
	g.Print()
}
