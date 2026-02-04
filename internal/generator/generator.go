package generator

import "math/rand"

type Generator interface {
	Generate(r *rand.Rand) any
}
