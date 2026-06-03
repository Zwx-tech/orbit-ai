package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ServiceConfig defines the structure for service configuration
type ServiceConfig struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	BinaryPath  string   `json:"binary_path"`
	Args        []string `json:"args"`
	Port        int      `json:"port"`
	HealthPath  string   `json:"health_path"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
}

// Config holds the list of configured services and local path overrides
type Config struct {
	Services        []ServiceConfig `json:"services"`
	HermesPath      string          `json:"hermes_path"`
	LlamaServerPath string          `json:"llama_server_path"`
	ModelsDir       string          `json:"models_dir"`
	ScriptsDir      string          `json:"scripts_dir"`
}

// ExpandHomePath replaces "~/" or "~" at the start of a path with the user's home directory.
func ExpandHomePath(path string) string {
	if path == "" {
		return ""
	}
	if path == "~" {
		home, err := os.UserHomeDir()
		if err == nil {
			return home
		}
		return path
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

// CheckBinary checks if the configured binary is available on the system path
func (sc *ServiceConfig) CheckBinary() (string, bool) {
	expandedPath := ExpandHomePath(sc.BinaryPath)
	path, err := exec.LookPath(expandedPath)
	if err != nil {
		return "", false
	}
	return path, true
}

// GetHermesPath returns the expanded path to hermes binary
func (c *Config) GetHermesPath() string {
	return ExpandHomePath(c.HermesPath)
}

// GetLlamaServerPath returns the expanded path to llama-server binary
func (c *Config) GetLlamaServerPath() string {
	return ExpandHomePath(c.LlamaServerPath)
}

// GetModelsDir returns the expanded path to models directory
func (c *Config) GetModelsDir() string {
	return ExpandHomePath(c.ModelsDir)
}

// GetScriptsDir returns the expanded path to scripts directory
func (c *Config) GetScriptsDir() string {
	return ExpandHomePath(c.ScriptsDir)
}

// Validate checks that all required configuration paths are provided.
func (c *Config) Validate() error {
	var missing []string
	if c.HermesPath == "" {
		missing = append(missing, "hermes_path")
	}
	if c.LlamaServerPath == "" {
		missing = append(missing, "llama_server_path")
	}
	if c.ModelsDir == "" {
		missing = append(missing, "models_dir")
	}
	if c.ScriptsDir == "" {
		missing = append(missing, "scripts_dir")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration path(s): %s", strings.Join(missing, ", "))
	}
	return nil
}

// LoadConfig attempts to load the config from a file.
// If the file does not exist, it returns an error instructing the user to create it.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("configuration file '%s' not found. Please copy config.json.example to '%s' and customize it", path, path)
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Validate loaded configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}
