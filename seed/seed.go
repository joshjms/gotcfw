package seed

import "math/rand"

var rng *rand.Rand

// Seed sets a deterministic source. Call before any Random() or constraint function.
func Seed(s int64) {
	rng = rand.New(rand.NewSource(s))
}

// Rand returns the active source, creating a random one if Seed was never called.
func Rand() *rand.Rand {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	return rng
}
