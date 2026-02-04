package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func Validate(cfg *Config) error {
	if cfg.Run.Mode == "" {
		return fmt.Errorf("run.mode is required")
	}

	if cfg.Run.RatePerSecond <= 0 {
		return fmt.Errorf("run.ratePerSecond must be > 0")
	}

	if cfg.Kafka.BootstrapServers == "" {
		return fmt.Errorf("kafka.bootstrapServers is required")
	}

	if cfg.Kafka.Topic == "" {
		return fmt.Errorf("kafka.topic is required")
	}

	if cfg.Schema.File == "" {
		return fmt.Errorf("schema.file is required")
	}

	return nil
}
