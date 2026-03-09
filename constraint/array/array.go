package array

import (
	"errors"
	"fmt"
	"slices"

	"github.com/joshjms/gotcfw/seed"
	"github.com/joshjms/gotcfw/template"
)

// Distinct fills arr with n distinct integers uniformly sampled from [min, max].
// Uses Fisher-Yates for small ranges, Floyd's algorithm for large ones.
func Distinct(arr *template.Array[*template.Integer], n, min, max int64) error {
	span := max - min + 1
	if span < n {
		return errors.New("constraint/array: range too small for distinct values")
	}
	r := seed.Rand()
	vals := make([]int64, n)
	if span <= 10*n {
		pool := make([]int64, span)
		for i := range pool {
			pool[i] = min + int64(i)
		}
		for i := int64(0); i < n; i++ {
			j := i + r.Int63n(span-i)
			pool[i], pool[j] = pool[j], pool[i]
			vals[i] = pool[i]
		}
	} else {
		chosen := make(map[int64]struct{}, n)
		for i := span - n; i < span; i++ {
			v := min + r.Int63n(i+1)
			if _, exists := chosen[v]; exists {
				v = min + i
			}
			chosen[v] = struct{}{}
		}
		idx := 0
		for v := range chosen {
			vals[idx] = v
			idx++
		}
	}
	arr.Populate(n, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(vals[i])
	})
	return nil
}

// Sorted fills arr with n integers in non-decreasing order sampled from [min, max].
func Sorted(arr *template.Array[*template.Integer], n, min, max int64) error {
	if max < min {
		return errors.New("constraint/array: max < min")
	}
	r := seed.Rand()
	vals := make([]int64, n)
	for i := range vals {
		vals[i] = min + r.Int63n(max-min+1)
	}
	slices.Sort(vals)
	arr.Populate(n, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(vals[i])
	})
	return nil
}

// SortedDistinct fills arr with n strictly increasing integers from [min, max].
func SortedDistinct(arr *template.Array[*template.Integer], n, min, max int64) error {
	if err := Distinct(arr, n, min, max); err != nil {
		return err
	}
	elems := arr.Elements()
	vals := make([]int64, len(elems))
	for i, e := range elems {
		vals[i] = e.(*template.Integer).Value()
	}
	slices.Sort(vals)
	arr.Populate(n, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(vals[i])
	})
	return nil
}

// Distribute returns n values in [min, max] that sum exactly to total.
// Useful for splitting a budget (e.g. sum of N across T test cases) before generation.
// Returns an error if the constraints are infeasible (n*min > total or n*max < total).
func Distribute(n int, min, max, total int64) ([]int64, error) {
	nn := int64(n)
	if nn*min > total {
		return nil, fmt.Errorf("constraint/array: total %d too small to distribute %d values with min %d", total, n, min)
	}
	if nn*max < total {
		return nil, fmt.Errorf("constraint/array: total %d too large to distribute %d values with max %d", total, n, max)
	}
	r := seed.Rand()
	vals := make([]int64, n)
	remaining := total
	for i := 0; i < n-1; i++ {
		rest := int64(n - 1 - i)
		lo := max64(min, remaining-rest*max)
		hi := min64(max, remaining-rest*min)
		vals[i] = lo + r.Int63n(hi-lo+1)
		remaining -= vals[i]
	}
	vals[n-1] = remaining
	return vals, nil
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// SumTo fills arr with n non-negative integers that sum exactly to target.
// Uses a stars-and-bars approach with random breakpoints.
func SumTo(arr *template.Array[*template.Integer], n, target int64) error {
	if n <= 0 {
		return errors.New("constraint/array: n must be positive")
	}
	r := seed.Rand()
	breaks := make([]int64, n-1)
	for i := range breaks {
		breaks[i] = r.Int63n(target + 1)
	}
	slices.Sort(breaks)
	vals := make([]int64, n)
	prev := int64(0)
	for i, b := range breaks {
		vals[i] = b - prev
		prev = b
	}
	vals[n-1] = target - prev
	arr.Populate(n, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(vals[i])
	})
	return nil
}
