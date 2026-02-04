package generator

import (
	"math/rand"
	"time"
)

type BoolGenerator struct{}

func (g *BoolGenerator) Generate(r *rand.Rand) any {
	return r.Intn(2) == 0
}

type TimestampWindowGenerator struct {
	Window string
}

func (g *TimestampWindowGenerator) Generate(r *rand.Rand) any {
	now := time.Now().UTC()

	switch g.Window {
	case "last_7_days":
		offset := time.Duration(r.Int63n(int64(7 * 24 * time.Hour)))
		return now.Add(-offset).Format(time.RFC3339)
	default:
		return now.Format(time.RFC3339)
	}
}
