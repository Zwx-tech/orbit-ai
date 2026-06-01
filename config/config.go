package config

import (
	"os/exec"
)

// ServiceConfig defines the structure for service configuration
type ServiceConfig struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	BinaryPath  string   `json:"binary_path"`
	Args        []string `json:"args"`
	Port        int      `json:"port"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
}

// Config holds the list of configured services
type Config struct {
	Services []ServiceConfig `json:"services"`
}

// CheckBinary checks if the configured binary is available on the system path
func (sc *ServiceConfig) CheckBinary() (string, bool) {
	path, err := exec.LookPath(sc.BinaryPath)
	if err != nil {
		return "", false
	}
	return path, true
}

// GetDefaultConfig returns the default configuration for local-ai-orbit
func GetDefaultConfig() *Config {
	return &Config{
		Services: []ServiceConfig{
			{
				ID:          "ollama",
				Name:        "Ollama",
				BinaryPath:  "ollama",
				Args:        []string{"serve"},
				Port:        11434,
				Description: "Local LLM orchestrator running standard Llama models.",
				Icon:        "🦙",
				Color:       "#F38BA8", // Pink
			},
			{
				ID:          "llama-server",
				Name:        "Llama Server",
				BinaryPath:  "toolbox",
				Args:        []string{"run", "--container", "my-env", "llama-server", "-m", "qwen.gguf"},
				Port:        8080,
				Description: "Fast, concurrent qwen.gguf model server in a Toolbx container.",
				Icon:        "📦",
				Color:       "#89B4FA", // Blue
			},
			{
				ID:          "openviking-server",
				Name:        "OpenViking Server",
				BinaryPath:  "openviking-server",
				Args:        []string{},
				Port:        1933,
				Description: "Performance-oriented Viking UI server & routing daemon.",
				Icon:        "🛡️",
				Color:       "#A6E3A1", // Green
			},
		},
	}
}
