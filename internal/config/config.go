package config

type Config struct {
	Run    RunConfig              `yaml:"run"`
	Kafka  KafkaConfig            `yaml:"kafka"`
	Schema SchemaConfig           `yaml:"schema"`
	Fields map[string]FieldConfig `yaml:"fields"`
}

type RunConfig struct {
	Seed            int64  `yaml:"seed"`
	Mode            string `yaml:"mode"`
	RatePerSecond   int    `yaml:"ratePerSecond"`
	DurationSeconds int    `yaml:"durationSeconds"`
}

type KafkaConfig struct {
	BootstrapServers string `yaml:"bootstrapServers"`
	Topic            string `yaml:"topic"`
}

type SchemaConfig struct {
	File string `yaml:"file"`
}

type FieldConfig struct {
	Generator string   `yaml:"generator"`
	Values    []string `yaml:"values,omitempty"`
	Weights   []int    `yaml:"weights,omitempty"`
	Min       *int     `yaml:"min,omitempty"`
	Max       *int     `yaml:"max,omitempty"`
	Window    string   `yaml:"window,omitempty"`
	Static    *string  `yaml:"static,omitempty"`
}
