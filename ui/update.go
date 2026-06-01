package ui

import (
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
			res := service.ProbeService(s.ID, s.Port)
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
				// Force active log viewport update
				m.updateActiveViewport()
			case FocusScripts:
				if len(m.Scripts) > 0 {
					m.SelectedScriptIndex--
					if m.SelectedScriptIndex < 0 {
						m.SelectedScriptIndex = len(m.Scripts) - 1
					}
				}
			case FocusViewport:
				// Scroll viewport up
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
				// Force active log viewport update
				m.updateActiveViewport()
			case FocusScripts:
				if len(m.Scripts) > 0 {
					m.SelectedScriptIndex++
					if m.SelectedScriptIndex >= len(m.Scripts) {
						m.SelectedScriptIndex = 0
					}
				}
			case FocusViewport:
				// Scroll viewport down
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

		case "tab":
			// Switch focus based on selected tab and script availability
			if m.SidebarIndex == 0 {
				m.FocusState = FocusSidebar
			} else if m.SidebarIndex == 2 && len(m.Scripts) > 0 {
				// Cycle for Llama Server: Sidebar (0) -> Scripts (2) -> Viewport (1) -> Sidebar (0)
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
				// Cycle for other pages: Sidebar (0) -> Viewport (1) -> Sidebar (0)
				if m.FocusState == FocusSidebar {
					m.FocusState = FocusViewport
				} else {
					m.FocusState = FocusSidebar
				}
			}
			m.SidebarFocus = (m.FocusState == FocusSidebar)

		case "enter", " ":
			if m.SidebarIndex == 2 && m.FocusState == FocusScripts && len(m.Scripts) > 0 {
				// Select current script as active configuration
				m.ActiveScriptPath = m.Scripts[m.SelectedScriptIndex]
				for i, svc := range m.Config.Services {
					if svc.ID == "llama-server" {
						m.Config.Services[i].BinaryPath = "bash"
						m.Config.Services[i].Args = []string{m.ActiveScriptPath}
					}
				}
			} else if m.SidebarIndex > 0 {
				// Toggle start/stop of selected service
				svc := m.GetActiveService()
				if svc != nil {
					status := m.Statuses[svc.ID]
					if status == service.StatusStopped || status == service.StatusError {
						m.Statuses[svc.ID] = service.StatusProbing
						// Clear logs on a fresh start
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

		case "c":
			// Clear logs of selected service
			if m.SidebarIndex > 0 {
				svcID := m.GetActiveServiceID()
				if svcID != "" {
					m.LogBuffers[svcID].Clear()
					m.updateActiveViewport()
				}
			}

		case "r":
			// Trigger a manual probe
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
