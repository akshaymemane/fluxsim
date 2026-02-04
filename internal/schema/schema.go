package schema

import (
	"bytes"
	"os"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

type Schema struct {
	compiled *jsonschema.Schema
}

func Load(path string) (*Schema, error) {
	compiler := jsonschema.NewCompiler()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := compiler.AddResource(path, bytes.NewReader(data)); err != nil {
		return nil, err
	}

	s, err := compiler.Compile(path)
	if err != nil {
		return nil, err
	}

	return &Schema{compiled: s}, nil
}

func (s *Schema) Validate(event any) error {
	return s.compiled.Validate(event)
}
