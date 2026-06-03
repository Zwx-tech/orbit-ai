package ui

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	
	"local-ai-orbit/config"
	"local-ai-orbit/service"
)

// Msg definitions for Bubble Tea loop
type TickMsg time.Time

// ListenForLogs waits for a log message on the channel
func ListenForLogs(ch chan service.LogMsg) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

// ListenForStatuses waits for a status update message
func ListenForStatuses(ch chan service.StatusMsg) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

// ListenForProbeResults waits for an HTTP probe result
func ListenForProbeResults(ch chan service.ProbeResult) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

// TickCmd triggers a UI repaint and periodic loop tick
func TickCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// startPeriodicProber runs in the background to periodically check ports
func (m *Model) startPeriodicProber() {
	m.probeAll()

	ticker := time.NewTicker(3 * time.Second)
	for range ticker.C {
		m.probeAll()
	}
}

// probeAll issues asynchronous HTTP probes for all configured services
func (m *Model) probeAll() {
	for _, svc := range m.Config.Services {
		go func(s config.ServiceConfig) {
			res := service.ProbeService(s.ID, s.Port, s.HealthPath)
			m.ProbeResultChan <- res
		}(svc)
	}
}

// Init initializes the Bubble Tea model and returns initial commands
func (m *Model) Init() tea.Cmd {
	// Scan ~/llms/scripts for executable scripts on startup
	m.scanScripts()

	// Start the background prober goroutine
	go m.startPeriodicProber()

	return tea.Batch(
		m.Spinner.Tick,
		ListenForLogs(m.LogChan),
		ListenForStatuses(m.StatusChan),
		ListenForProbeResults(m.ProbeResultChan),
		TickCmd(),
	)
}

// Update handles incoming messages and updates state
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			// Terminate all processes upon exit
			m.Manager.StopAll()
			return m, tea.Quit

		case "up", "k":
			switch m.FocusState {
			case FocusSidebar:
				m.SidebarIndex--
				if m.SidebarIndex < 0 {
					m.SidebarIndex = len(m.Config.Services)
				}
				m.FocusState = FocusSidebar
				m.SidebarFocus = true
				m.updateActiveViewport()
			case FocusScripts:
				if m.SidebarIndex == 0 {
					m.CreatorActiveField--
					if m.CreatorActiveField < 0 {
						m.CreatorActiveField = 1
					}
				} else if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 {
					if m.ModelDropdownExpanded {
						if len(m.Models) > 0 {
							m.DropdownScrollIndex--
							if m.DropdownScrollIndex < 0 {
								m.DropdownScrollIndex = len(m.Models) - 1
							}
						}
					} else {
						m.CreatorActiveField--
						if m.CreatorActiveField < 0 {
							m.CreatorActiveField = 7
						}
					}
				} else if len(m.Scripts) > 0 {
					// Service pane: cycle scripts list
					m.SelectedScriptIndex--
					if m.SelectedScriptIndex < 0 {
						m.SelectedScriptIndex = len(m.Scripts) - 1
					}
				}
			case FocusViewport:
				svcID := m.GetActiveServiceID()
				if svcID != "" {
					if vp, ok := m.Viewports[svcID]; ok {
						var vpCmd tea.Cmd
						vp, vpCmd = vp.Update(msg)
						m.Viewports[svcID] = vp
						cmds = append(cmds, vpCmd)
					}
				}
			}

		case "down", "j":
			switch m.FocusState {
			case FocusSidebar:
				m.SidebarIndex++
				if m.SidebarIndex > len(m.Config.Services) {
					m.SidebarIndex = 0
				}
				m.FocusState = FocusSidebar
				m.SidebarFocus = true
				m.updateActiveViewport()
			case FocusScripts:
				if m.SidebarIndex == 0 {
					m.CreatorActiveField++
					if m.CreatorActiveField > 1 {
						m.CreatorActiveField = 0
					}
				} else if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 {
					if m.ModelDropdownExpanded {
						if len(m.Models) > 0 {
							m.DropdownScrollIndex++
							if m.DropdownScrollIndex >= len(m.Models) {
								m.DropdownScrollIndex = 0
							}
						}
					} else {
						m.CreatorActiveField++
						if m.CreatorActiveField > 7 {
							m.CreatorActiveField = 0
						}
					}
				} else if len(m.Scripts) > 0 {
					// Service pane: cycle scripts list
					m.SelectedScriptIndex++
					if m.SelectedScriptIndex >= len(m.Scripts) {
						m.SelectedScriptIndex = 0
					}
				}
			case FocusViewport:
				svcID := m.GetActiveServiceID()
				if svcID != "" {
					if vp, ok := m.Viewports[svcID]; ok {
						var vpCmd tea.Cmd
						vp, vpCmd = vp.Update(msg)
						m.Viewports[svcID] = vp
						cmds = append(cmds, vpCmd)
					}
				}
			}

		case "left", "h":
			if m.SidebarIndex == 0 && m.FocusState == FocusScripts {
				m.CreatorActiveField--
				if m.CreatorActiveField < 0 {
					m.CreatorActiveField = 1
				}
			} else if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 && m.FocusState == FocusScripts && !m.ModelDropdownExpanded {
				switch m.CreatorActiveField {
				case 1: // Context
					m.SelectedContext--
					if m.SelectedContext < 0 {
						m.SelectedContext = len(ContextSizes) - 1
					}
				case 2: // NGL
					m.SelectedNGL--
					if m.SelectedNGL < 0 {
						m.SelectedNGL = len(NGLOptions) - 1
					}
				case 3: // Parallel
					m.SelectedParallel--
					if m.SelectedParallel < 0 {
						m.SelectedParallel = len(ParallelOptions) - 1
					}
				case 4: // Batch
					m.SelectedBatch--
					if m.SelectedBatch < 0 {
						m.SelectedBatch = len(BatchOptions) - 1
					}
				case 5: // KV Cache
					m.SelectedKVCache--
					if m.SelectedKVCache < 0 {
						m.SelectedKVCache = len(KVCacheOptions) - 1
					}
				case 6: // Flash Attention
					m.FlashAttention = !m.FlashAttention
				}
			}

		case "right", "l":
			if m.SidebarIndex == 0 && m.FocusState == FocusScripts {
				m.CreatorActiveField++
				if m.CreatorActiveField > 1 {
					m.CreatorActiveField = 0
				}
			} else if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 && m.FocusState == FocusScripts && !m.ModelDropdownExpanded {
				switch m.CreatorActiveField {
				case 1: // Context
					m.SelectedContext++
					if m.SelectedContext >= len(ContextSizes) {
						m.SelectedContext = 0
					}
				case 2: // NGL
					m.SelectedNGL++
					if m.SelectedNGL >= len(NGLOptions) {
						m.SelectedNGL = 0
					}
				case 3: // Parallel
					m.SelectedParallel++
					if m.SelectedParallel >= len(ParallelOptions) {
						m.SelectedParallel = 0
					}
				case 4: // Batch
					m.SelectedBatch++
					if m.SelectedBatch >= len(BatchOptions) {
						m.SelectedBatch = 0
					}
				case 5: // KV Cache
					m.SelectedKVCache++
					if m.SelectedKVCache >= len(KVCacheOptions) {
						m.SelectedKVCache = 0
					}
				case 6: // Flash Attention
					m.FlashAttention = !m.FlashAttention
				}
			}

		case "esc":
			if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 {
				if m.ModelDropdownExpanded {
					m.ModelDropdownExpanded = false
				} else {
					m.LlamaPanelMode = 0
					m.FocusState = FocusScripts
				}
			}

		case "n", "a":
			if m.SidebarIndex == 2 && m.LlamaPanelMode == 0 && m.FocusState == FocusScripts {
				m.LlamaPanelMode = 1
				m.CreatorActiveField = 0
				m.CreatorSuccessMsg = ""
				m.CreatorErrorMsg = ""
				m.ModelDropdownExpanded = false
			}

		case "tab":
			if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 {
				if m.ModelDropdownExpanded {
					m.ModelDropdownExpanded = false
				} else {
					m.LlamaPanelMode = 0
					m.FocusState = FocusScripts
				}
			} else if m.SidebarIndex == 0 {
				if m.FocusState == FocusSidebar {
					m.FocusState = FocusScripts
					m.CreatorActiveField = 0
				} else {
					m.FocusState = FocusSidebar
				}
			} else if m.SidebarIndex == 2 && len(m.Scripts) > 0 {
				switch m.FocusState {
				case FocusSidebar:
					m.FocusState = FocusScripts
				case FocusScripts:
					m.FocusState = FocusViewport
				case FocusViewport:
					m.FocusState = FocusSidebar
				default:
					m.FocusState = FocusSidebar
				}
			} else {
				if m.FocusState == FocusSidebar {
					m.FocusState = FocusViewport
				} else {
					m.FocusState = FocusSidebar
				}
			}
			m.SidebarFocus = (m.FocusState == FocusSidebar)

		case "enter", " ":
			if m.SidebarIndex == 0 && m.FocusState == FocusScripts {
				if m.CreatorActiveField == 0 {
					// Start all services
					for _, svc := range m.Config.Services {
						status := m.Statuses[svc.ID]
						if status == service.StatusStopped || status == service.StatusError {
							m.Statuses[svc.ID] = service.StatusProbing
							m.LogBuffers[svc.ID].Clear()
							go func(s config.ServiceConfig) {
								_ = m.Manager.Start(s)
							}(svc)
						}
					}
					m.updateActiveViewport()
				} else if m.CreatorActiveField == 1 {
					// Open Hermes TUI
					c := exec.Command(m.Config.GetHermesPath(), "--tui")
					return m, tea.ExecProcess(c, func(err error) tea.Msg {
						return nil
					})
				}
			} else if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 && m.FocusState == FocusScripts {
				if m.ModelDropdownExpanded {
					if len(m.Models) > 0 {
						m.SelectedModelIndex = m.DropdownScrollIndex
					}
					m.ModelDropdownExpanded = false
				} else {
					switch m.CreatorActiveField {
					case 0:
						m.ModelDropdownExpanded = true
						m.DropdownScrollIndex = m.SelectedModelIndex
					case 6:
						m.FlashAttention = !m.FlashAttention
					case 7:
						m.CreatorSuccessMsg = ""
						m.CreatorErrorMsg = ""
						err := m.writeCreatedScript()
						if err != nil {
							m.CreatorErrorMsg = fmt.Sprintf("Error: %v", err)
						} else {
							modelFile := m.Models[m.SelectedModelIndex]
							cleanModel := strings.ToLower(strings.TrimSuffix(modelFile, ".gguf"))
							m.CreatorSuccessMsg = fmt.Sprintf("Success! start_%s.sh created and registered.", cleanModel)
							m.LlamaPanelMode = 0
							m.FocusState = FocusScripts
						}
					}
				}
			} else if m.SidebarIndex == 2 && m.FocusState == FocusScripts && len(m.Scripts) > 0 && m.LlamaPanelMode == 0 {
				// Select current script as active configuration
				m.ActiveScriptPath = m.Scripts[m.SelectedScriptIndex]
				for i, svc := range m.Config.Services {
					if svc.ID == "llama-server" {
						m.Config.Services[i].BinaryPath = "bash"
						m.Config.Services[i].Args = []string{m.ActiveScriptPath}
					}
				}
			} else if m.SidebarIndex > 0 && m.SidebarIndex <= len(m.Config.Services) {
				// Toggle start/stop of selected service
				svc := m.GetActiveService()
				if svc != nil {
					status := m.Statuses[svc.ID]
					if status == service.StatusStopped || status == service.StatusError {
						m.Statuses[svc.ID] = service.StatusProbing
						m.LogBuffers[svc.ID].Clear()
						m.updateActiveViewport()
						
						go func(s config.ServiceConfig) {
							_ = m.Manager.Start(s)
						}(*svc)
					} else {
						go func(id string) {
							_ = m.Manager.Stop(id)
						}(svc.ID)
					}
				}
			}

		case "d":
			// Set highlighted script as persistent default script
			if m.SidebarIndex == 2 && m.FocusState == FocusScripts && len(m.Scripts) > 0 {
				m.ActiveScriptPath = m.Scripts[m.SelectedScriptIndex]
				for i, svc := range m.Config.Services {
					if svc.ID == "llama-server" {
						m.Config.Services[i].BinaryPath = "bash"
						m.Config.Services[i].Args = []string{m.ActiveScriptPath}
					}
				}
				// Save path persistently to configured scripts directory's .default_script
				m.MakeActiveScriptDefault()
			}

		case "c":
			if m.SidebarIndex > 0 && m.SidebarIndex <= len(m.Config.Services) {
				svcID := m.GetActiveServiceID()
				if svcID != "" {
					m.LogBuffers[svcID].Clear()
					m.updateActiveViewport()
				}
			}

		case "r":
			go m.probeAll()
		}

	case service.LogMsg:
		// Append log to buffer
		if buf, ok := m.LogBuffers[msg.ServiceID]; ok {
			buf.Append(msg.Content)
			
			// Update active viewport if this log belongs to it
			if vp, ok := m.Viewports[msg.ServiceID]; ok {
				vp.SetContent(buf.Content())
				// Automatically scroll to bottom for live logs
				vp.GotoBottom()
				m.Viewports[msg.ServiceID] = vp
			}
		}
		cmds = append(cmds, ListenForLogs(m.LogChan))

	case service.StatusMsg:
		// Update status from manager
		m.Statuses[msg.ServiceID] = msg.Status
		if msg.Status == service.StatusError {
			m.Errors[msg.ServiceID] = msg.Error
		} else {
			delete(m.Errors, msg.ServiceID)
		}
		
		// If started or stopped, refresh the viewport
		if msg.ServiceID == m.GetActiveServiceID() {
			m.updateActiveViewport()
		}
		cmds = append(cmds, ListenForStatuses(m.StatusChan))

	case service.ProbeResult:
		// Update prober result
		m.ProbingResults[msg.ServiceID] = msg
		
		// Resolve running status based on HTTP probe
		currentStatus := m.Statuses[msg.ServiceID]
		if msg.IsUp {
			// If it's responding to ports, it is running
			m.Statuses[msg.ServiceID] = service.StatusRunning
			delete(m.Errors, msg.ServiceID)
		} else {
			// If it's down but we think it's running or probing, update state
			if currentStatus == service.StatusRunning {
				m.Statuses[msg.ServiceID] = service.StatusProbing
			}
		}
		cmds = append(cmds, ListenForProbeResults(m.ProbeResultChan))

	case spinner.TickMsg:
		var spinCmd tea.Cmd
		m.Spinner, spinCmd = m.Spinner.Update(msg)
		cmds = append(cmds, spinCmd)

	case TickMsg:
		// Keep the timer ticking for periodic probes
		cmds = append(cmds, TickCmd())

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.Ready = true
		
		// 1. Calculate Sidebar Width
		sidebarWidth := 32
		
		// 2. Calculate Right Panel Width
		rightWidth := m.Width - sidebarWidth - 2
		if rightWidth < 20 {
			rightWidth = 20
		}
		
		// 3. Calculate Viewport Width:
		// contentWidth = rightWidth - 2 (borders) - 4 (padding) = rightWidth - 6
		// vpWidth = contentWidth - 2 (logStyle borders) = rightWidth - 8
		vpWidth := rightWidth - 8
		if vpWidth < 10 {
			vpWidth = 10
		}
		
		// 4. Calculate Right Panel Height
		rightHeight := m.Height - 6
		if rightHeight < 10 {
			rightHeight = 10
		}
		
		// 5. Calculate Viewport Height
		// vpHeight = rightHeight - 11
		vpHeight := rightHeight - 11
		if vpHeight < 3 {
			vpHeight = 3
		}

		// Initialize/update viewports for all services
		for _, svc := range m.Config.Services {
			if _, ok := m.Viewports[svc.ID]; !ok {
				vp := viewport.New(vpWidth, vpHeight)
				vp.SetContent(m.LogBuffers[svc.ID].Content())
				m.Viewports[svc.ID] = vp
			} else {
				vp := m.Viewports[svc.ID]
				vp.Width = vpWidth
				vp.Height = vpHeight
				vp.SetContent(m.LogBuffers[svc.ID].Content())
				m.Viewports[svc.ID] = vp
			}
		}
	}

	return m, tea.Batch(cmds...)
}

// updateActiveViewport updates the currently selected service's viewport text content
func (m *Model) updateActiveViewport() {
	svcID := m.GetActiveServiceID()
	if svcID == "" {
		return
	}
	
	if vp, ok := m.Viewports[svcID]; ok {
		vp.SetContent(m.LogBuffers[svcID].Content())
		vp.GotoBottom()
		m.Viewports[svcID] = vp
	}
}
