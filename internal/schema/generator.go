package schema

import (
	"time"

	"github.com/google/uuid"
)

func GenerateDummy() map[string]any {
	return map[string]any{
		"id":         uuid.NewString(),
		"title":      "Sample ticket",
		"priority":   "P2",
		"created_at": time.Now().UTC().Format(time.RFC3339),
		"is_open":    true,
	}
}
