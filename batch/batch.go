package batch

import "github.com/joshjms/gotcfw/seed"

// CaseFunc generates one test case. It receives the 1-based case index.
type CaseFunc func(caseIndex int) ([]string, error)

// Result holds the output (or error) for one test case.
type Result struct {
	Index int
	Lines []string
	Err   error
}

// Batch runs a CaseFunc n times.
type Batch struct {
	n     int
	genFn CaseFunc
}

// New creates a Batch of n test cases.
func New(n int, fn CaseFunc) *Batch {
	return &Batch{n: n, genFn: fn}
}

// Run executes all cases without a fixed seed.
func (b *Batch) Run() []Result {
	results := make([]Result, b.n)
	for i := range b.n {
		lines, err := b.genFn(i + 1)
		results[i] = Result{Index: i + 1, Lines: lines, Err: err}
	}
	return results
}

// RunSeeded seeds the RNG as baseSeed+i before each case,
// making every case individually reproducible.
func (b *Batch) RunSeeded(baseSeed int64) []Result {
	results := make([]Result, b.n)
	for i := range b.n {
		seed.Seed(baseSeed + int64(i))
		lines, err := b.genFn(i + 1)
		results[i] = Result{Index: i + 1, Lines: lines, Err: err}
	}
	return results
}

// SubtaskResult holds all case results for one subtask.
type SubtaskResult struct {
	SubtaskIndex int // 1-based
	Cases        []Result
}

// Subtasks runs an ordered collection of Batches, one per subtask.
type Subtasks struct {
	batches []*Batch
}

// NewSubtasks creates an empty Subtasks collection.
func NewSubtasks() *Subtasks {
	return &Subtasks{}
}

// Add appends a batch as the next subtask. Returns itself for chaining.
func (s *Subtasks) Add(b *Batch) *Subtasks {
	s.batches = append(s.batches, b)
	return s
}

// Run executes all subtask batches without a fixed seed.
func (s *Subtasks) Run() []SubtaskResult {
	results := make([]SubtaskResult, len(s.batches))
	for i, b := range s.batches {
		results[i] = SubtaskResult{SubtaskIndex: i + 1, Cases: b.Run()}
	}
	return results
}

// RunSeeded runs all subtask batches deterministically.
// Subtask k uses baseSeed + k*10000 as its base, giving each subtask
// 10000 independent per-case seeds.
func (s *Subtasks) RunSeeded(baseSeed int64) []SubtaskResult {
	results := make([]SubtaskResult, len(s.batches))
	for i, b := range s.batches {
		results[i] = SubtaskResult{
			SubtaskIndex: i + 1,
			Cases:        b.RunSeeded(baseSeed + int64(i)*10000),
		}
	}
	return results
}
