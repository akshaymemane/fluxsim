package generator

import (
	"fmt"

	"github.com/akshaymemane/fluxsim/internal/config"
)

func Build(fc config.FieldConfig) (Generator, error) {
	switch fc.Generator {

	case "string.uuid":
		return &UUIDGenerator{}, nil

	case "string.static":
		return &StaticStringGenerator{Value: *fc.Static}, nil

	case "string.enum":
		return &EnumGenerator{
			Values:  fc.Values,
			Weights: fc.Weights,
		}, nil

	case "bool":
		return &BoolGenerator{}, nil

	case "timestamp.window":
		return &TimestampWindowGenerator{
			Window: fc.Window,
		}, nil

	default:
		return nil, fmt.Errorf("unknown generator: %s", fc.Generator)
	}
}
