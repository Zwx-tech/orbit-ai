package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	
	"local-ai-orbit/config"
	"local-ai-orbit/service"
)

// RollingBuffer implements a simple capped circular memory buffer for service logs
type RollingBuffer struct {
	mu    sync.RWMutex
	lines []string
	cap   int
}

// NewRollingBuffer creates a new rolling buffer with a maximum capacity
func NewRollingBuffer(capacity int) *RollingBuffer {
	return &RollingBuffer{
		lines: make([]string, 0, capacity),
		cap:   capacity,
	}
}

// Append adds a new line, discarding the oldest if capacity is reached
func (rb *RollingBuffer) Append(line string) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	
	// Clean up newlines if present
	line = strings.TrimRight(line, "\r\n")
	
	if len(rb.lines) >= rb.cap {
		// Shift elements to avoid reallocating a new slice constantly
		copy(rb.lines, rb.lines[1:])
		rb.lines[rb.cap-1] = line
	} else {
		rb.lines = append(rb.lines, line)
	}
}

// Content joins all lines with newlines
func (rb *RollingBuffer) Content() string {
	rb.mu.RLock()
	defer rb.mu.RUnlock()
	return strings.Join(rb.lines, "\n")
}

// Clear empties the buffer
func (rb *RollingBuffer) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.lines = rb.lines[:0]
}

// Focus state definitions
const (
	FocusSidebar = iota
	FocusViewport
	FocusScripts
)

// Model represents the Bubble Tea TUI application state
type Model struct {
	Config          *config.Config
	Manager         *service.ServiceManager
	LogChan         chan service.LogMsg
	StatusChan      chan service.StatusMsg
	ProbeResultChan chan service.ProbeResult
	
	// Sidebar state
	SidebarIndex int // 0: Dashboard/Overview, 1+: Service views, 4: Script Creator
	SidebarFocus bool // Retained for compatibility / back-compatibility logic
	FocusState   int  // 0: Sidebar, 1: Viewport, 2: Script Selector
	
	// Service runtime state
	LogBuffers     map[string]*RollingBuffer
	Statuses       map[string]service.ServiceStatus
	Errors         map[string]string
	ProbingResults map[string]service.ProbeResult
	
	// Llama activation scripts
	Scripts             []string
	ScriptModels        map[string]string
	SelectedScriptIndex int
	ActiveScriptPath    string
	DefaultScriptPath   string
	LlamaPanelMode      int // 0: Normal Logs & scripts selector, 1: Script Creator Wizard
	
	// Script Creator wizard state
	Models                []string
	SelectedModelIndex    int
	ModelDropdownExpanded bool
	DropdownScrollIndex   int
	SelectedContext       int // Index in ContextSizes
	SelectedNGL           int // Index in NGLOptions
	SelectedParallel      int // Index in ParallelOptions
	SelectedBatch         int // Index in BatchOptions
	SelectedKVCache       int // Index in KVCacheOptions
	FlashAttention        bool
	CreatorActiveField    int // 0: Model GGUF, 1: Context, 2: NGL, 3: Parallel, 4: Batch, 5: KV Cache, 6: Flash Attention, 7: Create Button
	CreatorSuccessMsg     string
	CreatorErrorMsg       string
	
	// UI Components
	Viewports map[string]viewport.Model
	Spinner   spinner.Model
	
	// Layout
	Width  int
	Height int
	Ready  bool
}

// extractModelName parses a script file content to find the GGUF model path and return its base name
func extractModelName(scriptPath string) string {
	content, err := os.ReadFile(scriptPath)
	if err != nil {
		return "Unknown Model"
	}
	
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if idx := strings.Index(line, ".gguf"); idx != -1 {
			startIdx := 0
			for i := idx; i >= 0; i-- {
				c := line[i]
				if c == '/' || c == '"' || c == '\'' || c == ' ' || c == '=' {
					startIdx = i + 1
					break
				}
			}
			modelName := line[startIdx : idx+5] // includes ".gguf"
			modelName = strings.Trim(modelName, "\"'\\$ ")
			modelName = filepath.Base(modelName)
			// Strip extension for a cleaner look
			modelName = strings.TrimSuffix(modelName, ".gguf")
			return modelName
		}
	}
	return "Custom Cmd"
}

// Globals for Script Creator options
var ContextSizes = []int{2048, 4096, 8192, 16384, 32768, 65536, 131072}
var NGLOptions = []int{0, 16, 32, 54, 85, 99}
var ParallelOptions = []int{1, 2, 4, 8}
var BatchOptions = []int{512, 1024, 2048, 4096}
var KVCacheOptions = []string{"f16", "q8_0", "q4_0"}

// scanScripts scans the configured scripts directory for .sh files
func (m *Model) scanScripts() {
	scriptsDir := m.Config.GetScriptsDir()

	files, err := os.ReadDir(scriptsDir)
	if err != nil {
		return
	}

	m.Scripts = []string{}
	m.ScriptModels = make(map[string]string)
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".sh" {
			path := filepath.Join(scriptsDir, file.Name())
			m.Scripts = append(m.Scripts, path)
			m.ScriptModels[path] = extractModelName(path)
		}
	}

	// 1. Load the persistent default script if it exists
	defaultPath := ""
	defaultFile := filepath.Join(scriptsDir, ".default_script")
	if data, err := os.ReadFile(defaultFile); err == nil {
		defaultPath = strings.TrimSpace(string(data))
	}
	m.DefaultScriptPath = defaultPath

	// 2. Resolve active script
	if len(m.Scripts) > 0 {
		m.ActiveScriptPath = m.Scripts[0] // Fallback
		
		// If persistent default script is valid and exists in our list, use it!
		if defaultPath != "" {
			for _, s := range m.Scripts {
				if s == defaultPath {
					m.ActiveScriptPath = defaultPath
					break
				}
			}
		}

		// Update Llama Server service command arguments to match the active script
		for i, svc := range m.Config.Services {
			if svc.ID == "llama-server" {
				m.Config.Services[i].BinaryPath = "bash"
				m.Config.Services[i].Args = []string{m.ActiveScriptPath}
			}
		}
	}
}

// scanModels scans the configured models directory for GGUF model files
func (m *Model) scanModels() {
	modelsDir := m.Config.GetModelsDir()

	files, err := os.ReadDir(modelsDir)
	if err != nil {
		return
	}

	m.Models = []string{}
	for _, file := range files {
		// Only list actual .gguf model files, ignoring multimodal projection helper files
		if !file.IsDir() && filepath.Ext(file.Name()) == ".gguf" && !strings.HasPrefix(file.Name(), "mmproj-") {
			m.Models = append(m.Models, file.Name())
		}
	}
}

// writeCreatedScript writes out a new bash startup script for llama-server based on wizard parameters
func (m *Model) writeCreatedScript() error {
	if len(m.Models) == 0 {
		return fmt.Errorf("no models available to create a script for")
	}

	scriptsDir := m.Config.GetScriptsDir()
	
	// Ensure directory exists
	_ = os.MkdirAll(scriptsDir, 0755)

	modelFile := m.Models[m.SelectedModelIndex]
	// Construct a clean, sanitized script filename: start_<model_name>.sh
	sanitizedModelName := strings.ToLower(strings.TrimSuffix(modelFile, ".gguf"))
	sanitizedModelName = strings.ReplaceAll(sanitizedModelName, " ", "_")
	sanitizedModelName = strings.ReplaceAll(sanitizedModelName, "-", "_")
	sanitizedModelName = strings.ReplaceAll(sanitizedModelName, ".", "_")
	
	scriptName := fmt.Sprintf("start_%s.sh", sanitizedModelName)
	scriptPath := filepath.Join(scriptsDir, scriptName)

	faFlag := ""
	if m.FlashAttention {
		faFlag = "-fa"
	}

	template := fmt.Sprintf(`#!/bin/bash

# Configuration
LLAMA_SERVER="%s"
MODEL_PATH="%s/%s"
PORT=8080

# Check if model exists
if [ ! -f "$MODEL_PATH" ]; then
    echo "Model not found at $MODEL_PATH"
    exit 1
fi

echo "Starting llama-server on port $PORT..."
"$LLAMA_SERVER" -m "$MODEL_PATH" --port "$PORT" -ngl %d -c %d --parallel %d -b %d --type-k %s --type-v %s %s
`, m.Config.GetLlamaServerPath(), m.Config.GetModelsDir(), modelFile, NGLOptions[m.SelectedNGL], ContextSizes[m.SelectedContext], ParallelOptions[m.SelectedParallel], BatchOptions[m.SelectedBatch], KVCacheOptions[m.SelectedKVCache], KVCacheOptions[m.SelectedKVCache], faFlag)

	err := os.WriteFile(scriptPath, []byte(template), 0755)
	if err != nil {
		return fmt.Errorf("failed to write script file: %w", err)
	}

	// Re-scan scripts directory so that the new script immediately appears in Llama Server pane
	m.scanScripts()
	
	return nil
}

// NewModel initializes the Bubble Tea model
func NewModel(cfg *config.Config, mgr *service.ServiceManager, logChan chan service.LogMsg, statusChan chan service.StatusMsg) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinner.New().Style // We will colorize this dynamically in view.go

	m := Model{
		Config:                cfg,
		Manager:               mgr,
		LogChan:               logChan,
		StatusChan:            statusChan,
		ProbeResultChan:       make(chan service.ProbeResult, 10),
		SidebarIndex:          0,
		SidebarFocus:          true,
		FocusState:            FocusSidebar,
		LogBuffers:            make(map[string]*RollingBuffer),
		Statuses:              make(map[string]service.ServiceStatus),
		Errors:                make(map[string]string),
		ProbingResults:        make(map[string]service.ProbeResult),
		ScriptModels:          make(map[string]string),
		Viewports:             make(map[string]viewport.Model),
		Spinner:               s,
		LlamaPanelMode:        0,
		FlashAttention:        true,
		CreatorActiveField:    0,
		SelectedParallel:      0,
		SelectedBatch:         0,
		SelectedKVCache:       0,
		ModelDropdownExpanded: false,
	}

	// Initialize state maps for each service
	for _, svc := range cfg.Services {
		m.LogBuffers[svc.ID] = NewRollingBuffer(500) // Cap logs at 500 lines to prevent memory leak
		m.Statuses[svc.ID] = service.StatusStopped
	}

	// Scan ~/llms/models for GGUF files to populate the script creator list
	m.scanModels()

	return m
}

// GetActiveServiceID helper returns the active service ID or empty if overview is selected
func (m *Model) GetActiveServiceID() string {
	if m.SidebarIndex <= 0 || m.SidebarIndex-1 >= len(m.Config.Services) {
		return ""
	}
	return m.Config.Services[m.SidebarIndex-1].ID
}

// GetActiveService helper returns the active service config
func (m *Model) GetActiveService() *config.ServiceConfig {
	if m.SidebarIndex <= 0 || m.SidebarIndex-1 >= len(m.Config.Services) {
		return nil
	}
	return &m.Config.Services[m.SidebarIndex-1]
}

// MakeActiveScriptDefault saves the currently active script as the persistent default script
func (m *Model) MakeActiveScriptDefault() {
	if m.ActiveScriptPath == "" {
		return
	}
	scriptsDir := m.Config.GetScriptsDir()
	defaultFile := filepath.Join(scriptsDir, ".default_script")
	_ = os.WriteFile(defaultFile, []byte(m.ActiveScriptPath), 0644)
	m.DefaultScriptPath = m.ActiveScriptPath
}
