// Generates a single file with T test cases where sum(N) <= 50.
// Each test case has an array A of N distinct integers in [1, 1000].
//
// Output format:
//
//	T
//	N
//	A[1] ... A[N]    <- repeated T times
package main

import (
	"log"
	"strings"

	"github.com/joshjms/gotcfw/batch"
	"github.com/joshjms/gotcfw/constraint/array"
	"github.com/joshjms/gotcfw/generator"
	"github.com/joshjms/gotcfw/output"
	"github.com/joshjms/gotcfw/seed"
	"github.com/joshjms/gotcfw/template"
	"github.com/joshjms/gotcfw/validator"
)

func main() {
	seed.Seed(1337)

	const T = 6
	const sumLimit = 50

	// Distribute the N budget across T cases: each N in [2, 15], sum == sumLimit.
	ns, err := array.Distribute(T, 2, 15, sumLimit)
	if err != nil {
		log.Fatal(err)
	}

	lines, err := batch.NewMultiTest(T, func(i int) ([]string, error) {
		n := ns[i-1]

		A := &template.Array[*template.Integer]{}
		A.SetLabel("A")
		if err := array.Distinct(A, n, 1, 1000); err != nil {
			return nil, err
		}

		v := &validator.Validator{}
		v.Add("N in range", validator.InRange("N", n, 2, 15))
		v.Add("A distinct", validator.IsDistinct("A", extractVals(A)))

		N := (&template.Integer{}).SetValue(n)
		N.SetLabel("N")

		g := generator.NewGenerator([]string{"N", "A"})
		g.AddLabel("N", N)
		g.AddLabel("A", A)
		g.AttachValidator(v)
		return g.Generate()
	}).RunSeeded(1337)
	if err != nil {
		log.Fatal(err)
	}

	if err := output.WriteLines("input/multitest.txt", lines); err != nil {
		log.Fatal(err)
	}

	println(strings.Join(lines, "\n"))
}

func extractVals(a *template.Array[*template.Integer]) []int64 {
	elems := a.Elements()
	vals := make([]int64, len(elems))
	for i, e := range elems {
		vals[i] = e.(*template.Integer).Value()
	}
	return vals
}
