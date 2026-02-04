package generator

import "math/rand"

type EnumGenerator struct {
	Values  []string
	Weights []int
}

func (g *EnumGenerator) Generate(r *rand.Rand) any {
	if len(g.Weights) == 0 {
		return g.Values[r.Intn(len(g.Values))]
	}

	total := 0
	for _, w := range g.Weights {
		total += w
	}

	n := r.Intn(total)
	cum := 0
	for i, w := range g.Weights {
		cum += w
		if n < cum {
			return g.Values[i]
		}
	}

	return g.Values[len(g.Values)-1]
}
