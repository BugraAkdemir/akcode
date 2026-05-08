// Package config handles loading and accessing application configuration
// from config.yaml and optional .env overrides.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Provider represents an AI backend provider type.
type Provider string

const (
	ProviderOpenAI   Provider = "openai"
	ProviderOllama   Provider = "ollama"
	ProviderOllama2  Provider = "ollama2" // alias
)

// Config holds all application settings.
type Config struct {
	Provider     Provider `yaml:"provider"`
	Model        string   `yaml:"model"`
	APIKey       string   `yaml:"api_key"`
	BaseURL      string   `yaml:"base_url"`
	OllamaURL    string   `yaml:"ollama_url"`
	SystemPrompt string   `yaml:"system_prompt"`
	Theme        string   `yaml:"theme"`
	MaxTokens    int      `yaml:"max_tokens"`
}

// Default returns sensible defaults.
func Default() *Config {
	return &Config{
		Provider:  ProviderOpenAI,
		Model:     "gpt-4o",
		BaseURL:   "https://api.openai.com/v1",
		OllamaURL: "http://localhost:11434",
		SystemPrompt: `You are Akcode, an expert AI coding assistant embedded in a terminal editor.
When making code changes, always use Search/Replace blocks in this exact format:

<<<<<<< SEARCH
<exact existing code to find>
=======
<new code to replace with>
>>>>>>> REPLACE

Rules:
- SEARCH block must match the file content exactly (whitespace included).
- Provide one block per logical change.
- Explain your changes briefly before the blocks.
- For new files, use a single block with empty SEARCH.`,
		Theme:     "dark",
		MaxTokens: 4096,
	}
}

// Load reads configuration in priority order:
// 1. ./config.yaml (current directory)
// 2. ~/.config/akcode/config.yaml
// 3. Environment variables (from .env then OS env)
func Load() (*Config, error) {
	// Load .env file if present (silently ignore if missing)
	_ = godotenv.Load()

	cfg := Default()

	// Try to load YAML config
	if data, err := readConfigFile(); err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("config parse error: %w", err)
		}
	}

	// Environment variable overrides (highest priority)
	if v := os.Getenv("AKCODE_PROVIDER"); v != "" {
		cfg.Provider = Provider(v)
	}
	if v := os.Getenv("AKCODE_MODEL"); v != "" {
		cfg.Model = v
	}
	if v := os.Getenv("AKCODE_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("OPENAI_API_KEY"); v != "" && cfg.APIKey == "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("AKCODE_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}
	if v := os.Getenv("AKCODE_OLLAMA_URL"); v != "" {
		cfg.OllamaURL = v
	}

	return cfg, nil
}

// readConfigFile tries to find and read a config.yaml file.
func readConfigFile() ([]byte, error) {
	// 1. Current directory
	if data, err := os.ReadFile("config.yaml"); err == nil {
		return data, nil
	}

	// 2. ~/.config/akcode/config.yaml
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	globalPath := filepath.Join(home, ".config", "akcode", "config.yaml")
	return os.ReadFile(globalPath)
}

// IsOllama reports whether the configured provider is Ollama.
func (c *Config) IsOllama() bool {
	return c.Provider == ProviderOllama || c.Provider == ProviderOllama2
}
