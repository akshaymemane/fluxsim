package generator

import (
	"math/rand"

	"github.com/google/uuid"
)

type UUIDGenerator struct{}

func (g *UUIDGenerator) Generate(_ *rand.Rand) any {
	return uuid.NewString()
}

type StaticStringGenerator struct {
	Value string
}

func (g *StaticStringGenerator) Generate(_ *rand.Rand) any {
	return g.Value
}
