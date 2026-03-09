package batch

import (
	"fmt"
	"strconv"

	"github.com/joshjms/gotcfw/seed"
)

// MultiTest generates a single file containing T test cases preceded by T on the first line.
type MultiTest struct {
	t     int
	genFn CaseFunc
}

// NewMultiTest creates a MultiTest of t cases using fn.
func NewMultiTest(t int, fn CaseFunc) *MultiTest {
	return &MultiTest{t: t, genFn: fn}
}

// Run executes all cases without a fixed seed and returns the combined lines.
func (m *MultiTest) Run() ([]string, error) {
	return m.run(-1, false)
}

// RunSeeded seeds the RNG per-case (baseSeed+i) and returns the combined lines.
func (m *MultiTest) RunSeeded(baseSeed int64) ([]string, error) {
	return m.run(baseSeed, true)
}

func (m *MultiTest) run(baseSeed int64, seeded bool) ([]string, error) {
	lines := []string{strconv.Itoa(m.t)}
	for i := range m.t {
		if seeded {
			seed.Seed(baseSeed + int64(i))
		}
		caseLines, err := m.genFn(i + 1)
		if err != nil {
			return nil, fmt.Errorf("case %d: %w", i+1, err)
		}
		lines = append(lines, caseLines...)
	}
	return lines, nil
}
