// Generates test cases across three subtasks with escalating N constraints.
// Each subtask writes 3 files: input/{subtask}-{case}.txt
//
//	Subtask 1: N in [2, 10]   — brute force range
//	Subtask 2: N in [2, 1000] — moderate range
//	Subtask 3: N in [2, 1e5]  — full constraints
//
// Each test case: a tree on N nodes.
package main

import (
	"fmt"
	"log"

	"github.com/joshjms/gotcfw/batch"
	"github.com/joshjms/gotcfw/constraint/graph"
	"github.com/joshjms/gotcfw/generator"
	"github.com/joshjms/gotcfw/output"
	"github.com/joshjms/gotcfw/template"
	"github.com/joshjms/gotcfw/validator"
)

func treeCase(minN, maxN int64) batch.CaseFunc {
	return func(_ int) ([]string, error) {
		N := &template.Integer{Min: minN, Max: maxN}
		N.SetLabel("N")
		N.Random()

		U := &template.Array[*template.Integer]{}
		V := &template.Array[*template.Integer]{}
		U.SetLabel("U")
		V.SetLabel("V")
		if err := graph.Tree(U, V, N.Value()); err != nil {
			return nil, err
		}

		us, vs := extractVals(U), extractVals(V)

		v := &validator.Validator{}
		v.Add("N in range", validator.InRange("N", N.Value(), minN, maxN))
		v.Add("is tree", validator.IsTree(N.Value(), us, vs))

		g := generator.NewGenerator([]string{"N", generator.Lines("U", "V")})
		g.AddLabel("N", N)
		g.AddLabel("U", U)
		g.AddLabel("V", V)
		g.AttachValidator(v)
		return g.Generate()
	}
}

func main() {
	results := batch.NewSubtasks().
		Add(batch.New(3, treeCase(2, 10))).    // subtask 1
		Add(batch.New(3, treeCase(2, 1000))). // subtask 2
		Add(batch.New(3, treeCase(2, 1e5))).  // subtask 3
		RunSeeded(42)

	w := output.NewWriter("input", "", "txt")
	if err := w.WriteSubtasks(results); err != nil {
		log.Fatal(err)
	}

	for _, st := range results {
		fmt.Printf("subtask %d: %d cases\n", st.SubtaskIndex, len(st.Cases))
		for _, r := range st.Cases {
			if r.Err != nil {
				fmt.Printf("  case %d: ERROR: %v\n", r.Index, r.Err)
			} else {
				fmt.Printf("  case %d: N=%s\n", r.Index, r.Lines[0])
			}
		}
	}
}

func extractVals(a *template.Array[*template.Integer]) []int64 {
	elems := a.Elements()
	vals := make([]int64, len(elems))
	for i, e := range elems {
		vals[i] = e.(*template.Integer).Value()
	}
	return vals
}
