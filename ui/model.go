package ui

import (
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
	SidebarIndex int // 0: Dashboard/Overview, 1+: Service views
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

// scanScripts scans the ~/llms/scripts directory for .sh files
func (m *Model) scanScripts() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "/home/stan" // Fallback
	}
	scriptsDir := filepath.Join(homeDir, "llms", "scripts")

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

	// Set default active script and override default llama-server config
	if len(m.Scripts) > 0 {
		m.ActiveScriptPath = m.Scripts[0]
		for i, svc := range m.Config.Services {
			if svc.ID == "llama-server" {
				m.Config.Services[i].BinaryPath = "bash"
				m.Config.Services[i].Args = []string{m.ActiveScriptPath}
			}
		}
	}
}

// NewModel initializes the Bubble Tea model
func NewModel(cfg *config.Config, mgr *service.ServiceManager, logChan chan service.LogMsg, statusChan chan service.StatusMsg) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinner.New().Style // We will colorize this dynamically in view.go

	m := Model{
		Config:          cfg,
		Manager:         mgr,
		LogChan:         logChan,
		StatusChan:      statusChan,
		ProbeResultChan: make(chan service.ProbeResult, 10),
		SidebarIndex:    0,
		SidebarFocus:    true,
		FocusState:      FocusSidebar,
		LogBuffers:      make(map[string]*RollingBuffer),
		Statuses:        make(map[string]service.ServiceStatus),
		Errors:          make(map[string]string),
		ProbingResults:  make(map[string]service.ProbeResult),
		ScriptModels:    make(map[string]string),
		Viewports:       make(map[string]viewport.Model),
		Spinner:         s,
	}

	// Initialize state maps for each service
	for _, svc := range cfg.Services {
		m.LogBuffers[svc.ID] = NewRollingBuffer(500) // Cap logs at 500 lines to prevent memory leak
		m.Statuses[svc.ID] = service.StatusStopped
	}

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
