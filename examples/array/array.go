// Generates a test case with three arrays under different constraints:
//   - A: N distinct values in [1, 1000]
//   - B: N values in non-decreasing order in [1, 100]
//   - C: N values that sum exactly to S
//
// Output format:
//
//	N S
//	A[1] ... A[N]
//	B[1] ... B[N]
//	C[1] ... C[N]
package main

import (
	"log"

	"github.com/joshjms/gotcfw/constraint/array"
	"github.com/joshjms/gotcfw/generator"
	"github.com/joshjms/gotcfw/seed"
	"github.com/joshjms/gotcfw/template"
)

func main() {
	seed.Seed(42)

	N := &template.Integer{Min: 5, Max: 10}
	S := &template.Integer{Min: 100, Max: 200}
	N.SetLabel("N")
	S.SetLabel("S")
	N.Random()
	S.Random()

	A := &template.Array[*template.Integer]{}
	A.SetLabel("A")
	if err := array.Distinct(A, N.Value(), 1, 1000); err != nil {
		log.Fatal(err)
	}

	B := &template.Array[*template.Integer]{}
	B.SetLabel("B")
	if err := array.Sorted(B, N.Value(), 1, 100); err != nil {
		log.Fatal(err)
	}

	C := &template.Array[*template.Integer]{}
	C.SetLabel("C")
	if err := array.SumTo(C, N.Value(), S.Value()); err != nil {
		log.Fatal(err)
	}

	g := generator.NewGenerator([]string{"N S", "A", "B", "C"})
	g.AddLabel("N", N)
	g.AddLabel("S", S)
	g.AddLabel("A", A)
	g.AddLabel("B", B)
	g.AddLabel("C", C)
	g.Print()
}
