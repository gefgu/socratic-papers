package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds application configuration
type Config struct {
	GeminiAPIKey       string `yaml:"gemini_api_key"`
	BoxIntervals       []int  `yaml:"box_intervals"`
	Editor             string `yaml:"editor"`
	QuizQuestionCount  int    `yaml:"quiz_question_count"`
}

// DefaultConfig returns configuration with sensible defaults
func DefaultConfig() *Config {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
	}

	return &Config{
		GeminiAPIKey:      os.Getenv("GEMINI_API_KEY"),
		BoxIntervals:      []int{1, 3, 7}, // 3-box system: 1 day, 3 days, 7 days
		Editor:            editor,
		QuizQuestionCount: 5,
	}
}

// LoadConfig loads configuration from .socratic-papers.yaml
func LoadConfig(path string) (*Config, error) {
	config := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist, use defaults
			return config, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Override with environment variable if set
	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		config.GeminiAPIKey = apiKey
	}

	return config, nil
}

// SaveConfig writes configuration to file
func SaveConfig(path string, config *Config) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.GeminiAPIKey == "" {
		return fmt.Errorf("Gemini API key is required. Set GEMINI_API_KEY environment variable or add it to .socratic-papers.yaml")
	}

	if len(c.BoxIntervals) != 3 {
		return fmt.Errorf("box_intervals must contain exactly 3 values for the 3-box Leitner system")
	}

	if c.QuizQuestionCount < 1 {
		return fmt.Errorf("quiz_question_count must be at least 1")
	}

	return nil
}
