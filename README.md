# gotcfw

A Go framework for generating, validating, and testing competitive programming test cases.

## Installation

```
go get github.com/joshjms/gotcfw
```

## Packages

| Package | Purpose |
|---|---|
| `template` | Data primitives: `Integer`, `Float`, `String`, `Array` |
| `seed` | Seeded RNG for reproducible generation |
| `constraint/array` | Array constraints: distinct, sorted, sum-to, distribute |
| `constraint/graph` | Graph generators: tree, simple graph, DAG |
| `validator` | Named constraint checks with aggregated error reporting |
| `generator` | Format-based output from labeled templates |
| `batch` | Batch and subtask execution with per-case seeding |
| `output` | Write results to `.in` files |
| `runner` | Compile and run C++ solutions to produce `.out` files |

## Quick start

```go
package main

import (
    "log"

    "github.com/joshjms/gotcfw/batch"
    "github.com/joshjms/gotcfw/constraint/array"
    "github.com/joshjms/gotcfw/generator"
    "github.com/joshjms/gotcfw/output"
    "github.com/joshjms/gotcfw/runner"
    "github.com/joshjms/gotcfw/template"
    "github.com/joshjms/gotcfw/validator"
)

func main() {
    results := batch.New(10, func(_ int) ([]string, error) {
        N := &template.Integer{Min: 1, Max: 100}
        N.SetLabel("N")
        N.Random()

        A := &template.Array[*template.Integer]{}
        A.SetLabel("A")
        if err := array.Distinct(A, N.Value(), 1, 1000); err != nil {
            return nil, err
        }

        v := &validator.Validator{}
        v.Add("N in range", validator.InRange("N", N.Value(), 1, 100))

        g := generator.NewGenerator([]string{"N", "A"})
        g.AddLabel("N", N)
        g.AddLabel("A", A)
        g.AttachValidator(v)
        return g.Generate()
    }).RunSeeded(1337)

    w := output.NewWriter("input", "", "in")
    if err := w.Write(results); err != nil {
        log.Fatal(err)
    }

    bin, err := runner.Compile("solution/solution.cpp")
    if err != nil {
        log.Fatal(err)
    }
    if err := runner.RunAll(bin, "input", "in", "out"); err != nil {
        log.Fatal(err)
    }
}
```

This writes `input/1.in` … `input/10.in` and runs `solution/solution.cpp` on each to produce `input/1.out` … `input/10.out`.

## Templates

### Integer

```go
N := &template.Integer{Min: 1, Max: 100}
N.SetLabel("N")
N.Random()          // uniform sample in [Min, Max]
N.SetValue(42)      // set explicitly (chainable)
N.Value()           // int64
```

### Float

```go
X := &template.Float{Min: 0.0, Max: 1.0, Prec: 4}
X.SetLabel("X")
X.Random()          // uniform sample in [Min, Max)
X.SetValue(1.0)     // set explicitly (chainable)
X.Value()           // float64
```

### String

```go
S := &template.String{MinLen: 3, MaxLen: 10, Alphabet: "ACGT"}
S.SetLabel("S")
S.Random()          // random length in [MinLen, MaxLen], chars from Alphabet
                    // default Alphabet: a-z
```

### Array

```go
A := &template.Array[*template.Integer]{}
A.SetLabel("A")
A.Populate(N.Value(), func(i int64) *template.Integer {
    return (&template.Integer{Min: 1, Max: 100}).Random()
})
```

Multidimensional:

```go
A := &template.Array[*template.Array[*template.Integer]]{}
A.SetLabel("A")
A.Populate(N.Value(), func(i int64) *template.Array[*template.Integer] {
    row := &template.Array[*template.Integer]{}
    row.SetLabel(A.ChildLabel(i))
    row.Populate(M.Value(), func(j int64) *template.Integer {
        return (&template.Integer{Min: 1, Max: 100}).Random()
    })
    return row
})
```

## Generator format

```go
g := generator.NewGenerator([]string{
    "N M",              // labels replaced by their values
    "A",                // 1D array → one line; 2D array → one line per row
    generator.Lines("U", "V"), // zip arrays: U[i] V[i] per line
})
```

## Constraints

### Array constraints

```go
array.Distinct(A, n, min, max)       // n distinct integers in [min, max]
array.Sorted(A, n, min, max)         // n integers, non-decreasing
array.SortedDistinct(A, n, min, max) // n integers, strictly increasing
array.SumTo(A, n, target)            // n non-negative integers summing to target

// split a budget across T test cases (e.g. sum(N_i) == S)
ns, err := array.Distribute(T, minN, maxN, S)
// ns[i] is the N value for test case i
```

### Graph constraints

```go
graph.Tree(U, V, n)              // random tree on n nodes
graph.Graph(U, V, n, m, simple) // random graph, m edges
graph.DAG(U, V, n, m, simple)   // random DAG, edges go low → high
```

## Validator

```go
v := &validator.Validator{}
v.Add("N in range",  validator.InRange("N", N.Value(), 1, 100))
v.Add("A distinct",  validator.IsDistinct("A", vals))
v.Add("A sorted",    validator.IsSorted("A", vals))
v.Add("sum ok",      validator.SumAtMost("N", ns, 1_000_000))
v.Add("is tree",     validator.IsTree(N.Value(), us, vs))
v.Add("custom",      func() error { ... })

g.AttachValidator(v) // runs before Generate()
```

## Batch and subtasks

```go
// Simple batch: 10 files, seeded
results := batch.New(10, genFn).RunSeeded(1337)

// Subtasks: different constraints per group
results := batch.NewSubtasks().
    Add(batch.New(5, makeCase(1, 10))).    // subtask 1: N ≤ 10
    Add(batch.New(5, makeCase(1, 1000))). // subtask 2: N ≤ 1000
    Add(batch.New(5, makeCase(1, 1e6))).  // subtask 3: N ≤ 10^6
    RunSeeded(1337)

w := output.NewWriter("input", "", "in")
w.Write(results)          // → input/1.in … input/10.in
w.WriteSubtasks(results)  // → input/1-1.in … input/3-5.in
```

## Multi-testcase files (T on top)

```go
ns, _ := array.Distribute(T, 1, N_MAX, SUM_LIMIT)

lines, _ := batch.NewMultiTest(T, func(i int) ([]string, error) {
    n := ns[i-1] // pre-distributed N for this case
    // ...
    return g.Generate()
}).RunSeeded(1337)

output.WriteLines("input/1.in", lines)
```

## Seed control

```go
seed.Seed(42)   // deterministic — same output every run
// omit         // random — different output each run
```

With `RunSeeded`, subtask k case j uses seed `baseSeed + k*10000 + j`, so each case can be reproduced individually.

## Examples

| Example | Description |
|---|---|
| `examples/array` | Distinct, sorted, and sum-to arrays |
| `examples/tree` | Random labeled tree |
| `examples/graph` | Tree, simple graph, and DAG |
| `examples/multitest` | T test cases in one file with sum(N) constraint |
| `examples/subtasks` | Three subtasks with escalating N, written to separate files |

Run any example:

```
go run examples/tree/tree.go
```
