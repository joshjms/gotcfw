package validator

import (
	"errors"
	"fmt"
	"strings"
)

type check struct {
	name string
	fn   func() error
}

// Validator collects named constraint checks and runs them all at once.
type Validator struct {
	checks []check
}

// ValidationError holds every check that failed.
type ValidationError struct {
	Failures []string
}

func (e *ValidationError) Error() string {
	return "validation failed:\n  " + strings.Join(e.Failures, "\n  ")
}

// Add registers a named check.
func (v *Validator) Add(name string, fn func() error) {
	v.checks = append(v.checks, check{name, fn})
}

// Validate runs all checks and returns a ValidationError if any fail.
func (v *Validator) Validate() error {
	var failures []string
	for _, c := range v.checks {
		if err := c.fn(); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", c.name, err))
		}
	}
	if len(failures) > 0 {
		return &ValidationError{Failures: failures}
	}
	return nil
}

// InRange returns a check that v is within [min, max].
func InRange(label string, v, min, max int64) func() error {
	return func() error {
		if v < min || v > max {
			return fmt.Errorf("%s=%d not in [%d, %d]", label, v, min, max)
		}
		return nil
	}
}

// IsDistinct returns a check that all values are unique.
func IsDistinct(label string, vals []int64) func() error {
	return func() error {
		seen := make(map[int64]struct{}, len(vals))
		for _, v := range vals {
			if _, exists := seen[v]; exists {
				return fmt.Errorf("%s has duplicate value %d", label, v)
			}
			seen[v] = struct{}{}
		}
		return nil
	}
}

// IsSorted returns a check that values are in non-decreasing order.
func IsSorted(label string, vals []int64) func() error {
	return func() error {
		for i := 1; i < len(vals); i++ {
			if vals[i] < vals[i-1] {
				return fmt.Errorf("%s is not sorted at index %d (%d > %d)", label, i, vals[i-1], vals[i])
			}
		}
		return nil
	}
}

// SumsTo returns a check that values sum to target.
func SumsTo(label string, vals []int64, target int64) func() error {
	return func() error {
		sum := int64(0)
		for _, v := range vals {
			sum += v
		}
		if sum != target {
			return fmt.Errorf("%s sums to %d, expected %d", label, sum, target)
		}
		return nil
	}
}

// SumAtMost returns a check that values sum to at most limit.
func SumAtMost(label string, vals []int64, limit int64) func() error {
	return func() error {
		sum := int64(0)
		for _, v := range vals {
			sum += v
		}
		if sum > limit {
			return fmt.Errorf("%s sums to %d, exceeds limit %d", label, sum, limit)
		}
		return nil
	}
}

// Custom is a convenience wrapper for an inline check with no external deps.
func Custom(name string, fn func() error) (string, func() error) {
	return name, fn
}

// IsTree checks that the given edge list (u, v pairs) forms a valid tree on n nodes.
func IsTree(n int64, us, vs []int64) func() error {
	return func() error {
		if int64(len(us)) != n-1 {
			return fmt.Errorf("expected %d edges for a tree, got %d", n-1, len(us))
		}
		parent := make([]int64, n+1)
		for i := range parent {
			parent[i] = int64(i)
		}
		var find func(int64) int64
		find = func(x int64) int64 {
			if parent[x] != x {
				parent[x] = find(parent[x])
			}
			return parent[x]
		}
		for i := range us {
			pu, pv := find(us[i]), find(vs[i])
			if pu == pv {
				return errors.New("edge creates a cycle")
			}
			parent[pu] = pv
		}
		return nil
	}
}
