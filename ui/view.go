package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	
	"local-ai-orbit/service"
)

// Define Lip Gloss theme colors (Catppuccin Mocha-inspired premium theme)
const (
	ColorBase      = "#1E1E2E" // Sleek dark background
	ColorText      = "#CDD6F4" // Soft white text
	ColorSubtext   = "#A6ADC8" // Muted gray text
	ColorLavender  = "#B4BEFE" // Lavender accent
	ColorMauve     = "#CBA6F7" // Purple primary active
	ColorBlue      = "#89B4FA" // Blue secondary
	ColorGreen     = "#A6E3A1" // Green for Running/Up
	ColorYellow    = "#F9E2AF" // Yellow for Probing/Warnings
	ColorRed       = "#F38BA8" // Red for Stopped/Errors
	ColorBorder    = "#313244" // Default border gray
	ColorFocus     = "#F5C2E7" // Pink/Rosewater for focus highlight
)

// Style definitions
var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorMauve)).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color(ColorMauve)).
			Padding(0, 2).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorSubtext)).
			Italic(true)

	sidebarStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(ColorBorder)).
			Padding(1, 1).
			Width(32)

	sidebarActiveBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(ColorMauve)).
				Padding(1, 1).
				Width(32)

	rightPaneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(ColorBorder)).
			Padding(1, 2)

	rightPaneFocusStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(ColorFocus)).
				Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorText))

	statusOkStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorGreen))

	statusWarnStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorYellow))

	statusErrStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorRed))

	sidebarHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorLavender)).
				Border(lipgloss.NormalBorder(), false, false, true, false).
				BorderForeground(lipgloss.Color(ColorBorder)).
				PaddingBottom(1).
				MarginBottom(1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorSubtext)).
			MarginTop(1)
)

// View renders the TUI screen as a single string
func (m *Model) View() string {
	if !m.Ready {
		return "Initializing Local AI Orbit Dashboard...\n" + m.Spinner.View()
	}

	// 1. Render Header
	runningCount := 0
	probingCount := 0
	stoppedCount := 0
	for _, status := range m.Statuses {
		switch status {
		case service.StatusRunning:
			runningCount++
		case service.StatusProbing:
			probingCount++
		default:
			stoppedCount++
		}
	}

	statusSummary := fmt.Sprintf(
		"🟢 %d Running  |  🟡 %d Probing  |  🔴 %d Stopped",
		runningCount, probingCount, stoppedCount,
	)

	headerText := fmt.Sprintf("📡  LOCAL AI ORBIT (GO EDITION)   ::   %s", statusSummary)
	header := headerStyle.Render(headerText)

	// 2. Render Sidebar
	sidebarContent := m.renderSidebar()
	var sidebar string
	if m.SidebarFocus {
		sidebar = sidebarActiveBorder.Render(sidebarContent)
	} else {
		sidebar = sidebarStyle.Render(sidebarContent)
	}

	// 3. Render Right Panel
	var rightPanel string
	sidebarWidth := 32
	rightWidth := m.Width - sidebarWidth - 2
	if rightWidth < 20 {
		rightWidth = 20
	}
	rightHeight := m.Height - 6
	if rightHeight < 10 {
		rightHeight = 10
	}

	if m.SidebarIndex == 0 {
		// Render System Health / Overview Panel
		content := m.renderOverviewPanel(rightWidth, rightHeight)
		rightPanel = rightPaneStyle.
			Width(rightWidth).
			Height(rightHeight).
			Render(content)
	} else {
		var content string
		if m.SidebarIndex == 2 && m.LlamaPanelMode == 1 {
			content = m.renderScriptCreatorPanel(rightWidth, rightHeight)
		} else {
			content = m.renderServicePanel(rightWidth, rightHeight)
		}
		
		style := rightPaneStyle
		if !m.SidebarFocus {
			style = rightPaneFocusStyle
		}
		
		rightPanel = style.
			Width(rightWidth).
			Height(rightHeight).
			Render(content)
	}

	// 4. Combine Columns
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, "  ", rightPanel)

	// 5. Render Footer / Help
	footer := m.renderFooter()

	// Put everything together
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m *Model) renderSidebar() string {
	var sb strings.Builder

	sb.WriteString(sidebarHeaderStyle.Render("⚡ SERVICES MONITOR"))
	sb.WriteString("\n")

	// Overview option
	overviewLabel := "📊 System Health Check"
	if m.SidebarIndex == 0 {
		if m.SidebarFocus {
			overviewLabel = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorMauve)).
				Render("▶ " + overviewLabel)
		} else {
			overviewLabel = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorText)).
				Render("▷ " + overviewLabel)
		}
	} else {
		overviewLabel = "  " + overviewLabel
	}
	sb.WriteString(overviewLabel + "\n\n")

	// Services list
	for i, svc := range m.Config.Services {
		status := m.Statuses[svc.ID]
		var statusIndicator string
		switch status {
		case service.StatusRunning:
			statusIndicator = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorGreen)).Render("●")
		case service.StatusProbing:
			statusIndicator = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorYellow)).Render(m.Spinner.View())
		case service.StatusError:
			statusIndicator = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorRed)).Render("✖")
		default:
			statusIndicator = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render("○")
		}

		itemLabel := fmt.Sprintf("%s %s %s", svc.Icon, svc.Name, statusIndicator)

		idx := i + 1
		if m.SidebarIndex == idx {
			if m.SidebarFocus {
				itemLabel = lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color(ColorMauve)).
					Render("▶ " + itemLabel)
			} else {
				itemLabel = lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color(ColorText)).
					Render("▷ " + itemLabel)
			}
		} else {
			itemLabel = "  " + itemLabel
		}
		sb.WriteString(itemLabel + "\n")
	}

	return sb.String()
}

func (m *Model) renderOverviewPanel(width, height int) string {
	var sb strings.Builder

	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorLavender)).Render("📊 SYSTEM HEALTH & DEPENDENCIES OVERVIEW"))
	sb.WriteString("\n\n")

	// Render details for each service in a nice grid/list
	missingBinaries := []string{}

	for _, svc := range m.Config.Services {
		// Health check: Check if binary exists
		binPath, exists := svc.CheckBinary()
		status := m.Statuses[svc.ID]
		probeRes := m.ProbingResults[svc.ID]

		sb.WriteString(fmt.Sprintf("%s %s\n", svc.Icon, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(svc.Color)).Render(svc.Name)))
		sb.WriteString(fmt.Sprintf("  ├─ Description : %s\n", svc.Description))
		
		// Port and endpoint status
		portText := fmt.Sprintf("localhost:%d", svc.Port)
		if status == service.StatusRunning {
			latencyText := ""
			if probeRes.Latency > 0 {
				latencyText = fmt.Sprintf(" (%v latency)", probeRes.Latency.Round(time.Microsecond))
			}
			portText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorGreen)).Render(portText + " 🟢 " + probeRes.Message + latencyText)
		} else if status == service.StatusProbing {
			portText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorYellow)).Render(portText + " 🟡 Probing connection...")
		} else {
			portText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render(portText + " 🔴 " + probeRes.Message)
		}
		sb.WriteString(fmt.Sprintf("  ├─ Target Port : %s\n", portText))

		// Binary check status
		var binText string
		if exists {
			binText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorGreen)).Render(fmt.Sprintf("Installed at %s", binPath))
		} else {
			binText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorRed)).Render(fmt.Sprintf("MISSING binary '%s'", svc.BinaryPath))
			missingBinaries = append(missingBinaries, fmt.Sprintf("%s (%s)", svc.Name, svc.BinaryPath))
		}
		sb.WriteString(fmt.Sprintf("  ├─ Host Binary : %s\n", binText))

		// Current State
		var stateText string
		switch status {
		case service.StatusRunning:
			stateText = statusOkStyle.Render("RUNNING")
		case service.StatusProbing:
			stateText = statusWarnStyle.Render("PROBING")
		case service.StatusError:
			errMsg := m.Errors[svc.ID]
			if errMsg == "" {
				errMsg = "Failed to run command"
			}
			stateText = statusErrStyle.Render(fmt.Sprintf("ERROR: %s", errMsg))
		default:
			stateText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render("STOPPED")
		}
		sb.WriteString(fmt.Sprintf("  └─ System State: %s\n\n", stateText))
	}

	// Missing components alert matching user's tailored request
	if len(missingBinaries) > 0 {
		alertBox := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color(ColorRed)).
			Padding(0, 1).
			MarginTop(1).
			Width(width - 6)

		var alertMsg strings.Builder
		alertMsg.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorRed)).Render("⚠️  HEALTH WARNING: MISSING DEPENDENCIES\n"))
		alertMsg.WriteString("The following components are not available on your system path:\n")
		for _, b := range missingBinaries {
			alertMsg.WriteString(fmt.Sprintf("  • %s\n", b))
		}
		alertMsg.WriteString("Please verify paths, runtimes, or Toolbx container installations.")
		sb.WriteString(alertBox.Render(alertMsg.String()))
	} else {
		successBox := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color(ColorGreen)).
			Padding(0, 1).
			MarginTop(1).
			Width(width - 6)
		
		successBoxContent := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorGreen)).Render("🏆 ALL HOST BINARIES AND COMMANDS ARE VERIFIED!")
		sb.WriteString(successBox.Render(successBoxContent))
	}

	sb.WriteString("\n")

	// Render interactive control buttons
	btnStyle := func(isActive bool) lipgloss.Style {
		s := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 2).
			MarginRight(2)
		if isActive {
			return s.
				BorderForeground(lipgloss.Color(ColorGreen)).
				Foreground(lipgloss.Color(ColorGreen)).
				Bold(true)
		}
		return s.
			BorderForeground(lipgloss.Color(ColorBorder)).
			Foreground(lipgloss.Color(ColorSubtext))
	}

	btn1Active := m.FocusState == FocusScripts && m.CreatorActiveField == 0
	btn2Active := m.FocusState == FocusScripts && m.CreatorActiveField == 1

	btn1 := btnStyle(btn1Active).Render("▶  START ALL SERVICES")
	btn2 := btnStyle(btn2Active).Render("💬 OPEN HERMES TUI")

	buttonsRow := lipgloss.JoinHorizontal(lipgloss.Center, btn1, btn2)
	
	guidance := ""
	if m.FocusState == FocusScripts {
		guidance = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Italic(true).MarginLeft(2).Render("💡 Use [←/→] or [h/l] to navigate buttons | Press [Enter] to run | [Tab] back to Sidebar") + "\n\n"
	}
	
	sb.WriteString(guidance + lipgloss.NewStyle().MarginLeft(2).Render(buttonsRow) + "\n")

	return sb.String()
}

func (m *Model) renderServicePanel(width, height int) string {
	svc := m.GetActiveService()
	if svc == nil {
		return ""
	}

	status := m.Statuses[svc.ID]
	probeRes := m.ProbingResults[svc.ID]

	var sb strings.Builder

	// Title bar
	titleText := fmt.Sprintf("%s  %s  ", svc.Icon, svc.Name)
	var statusText string
	switch status {
	case service.StatusRunning:
		latency := ""
		if probeRes.Latency > 0 {
			latency = fmt.Sprintf(" (%v latency)", probeRes.Latency.Round(time.Microsecond))
		}
		statusText = lipgloss.NewStyle().Background(lipgloss.Color(ColorGreen)).Foreground(lipgloss.Color(ColorBase)).Bold(true).Render(fmt.Sprintf(" RUNNING%s ", latency))
	case service.StatusProbing:
		statusText = lipgloss.NewStyle().Background(lipgloss.Color(ColorYellow)).Foreground(lipgloss.Color(ColorBase)).Bold(true).Render(" PROBING... ")
	case service.StatusError:
		statusText = lipgloss.NewStyle().Background(lipgloss.Color(ColorRed)).Foreground(lipgloss.Color(ColorBase)).Bold(true).Render(" FAILED/ERROR ")
	default:
		statusText = lipgloss.NewStyle().Background(lipgloss.Color(ColorSubtext)).Foreground(lipgloss.Color(ColorBase)).Bold(true).Render(" STOPPED ")
	}

	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, titleStyle.Render(titleText), statusText))
	sb.WriteString("\n")

	// Info section
	cmdStr := fmt.Sprintf("%s %s", svc.BinaryPath, strings.Join(svc.Args, " "))
	if len(cmdStr) > width-15 {
		cmdStr = cmdStr[:width-18] + "..."
	}
	sb.WriteString(fmt.Sprintf("Command: %s\n", lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render(cmdStr)))
	sb.WriteString(fmt.Sprintf("Port   : %d\n\n", svc.Port))

	// Error display if failed
	if status == service.StatusError {
		errMsg := m.Errors[svc.ID]
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(ColorRed)).Bold(true).Render("Error Log:\n"))
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(ColorRed)).Render(fmt.Sprintf("✖ %s\n\n", errMsg)))
	}

	// ----------------------------------------------------
	// Llama Activation Scripts Selector
	// ----------------------------------------------------
	scriptsSectionHeight := 0
	if svc.ID == "llama-server" && len(m.Scripts) > 0 {
		scriptsSectionHeight = 7
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorLavender)).Render("📁 ACTIVATION SCRIPT SELECTION (~/llms/scripts)") + "\n")
		
		focusHint := "Press [Tab] to enter Script Selector"
		if m.FocusState == FocusScripts {
			focusHint = "Select script with [Enter/Space] | Move with [↑/↓]"
		}
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Italic(true).Render(focusHint) + "\n")

		contentWidth := width - 6
		for idx, scriptPath := range m.Scripts {
			baseName := filepath.Base(scriptPath)
			baseName = strings.ReplaceAll(baseName, "\t", "")
			baseName = strings.TrimSpace(baseName)
			
			activeMarker := "○"
			if scriptPath == m.ActiveScriptPath {
				activeMarker = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorGreen)).Render("●")
			}
			
			defaultSuffix := ""
			if scriptPath == m.DefaultScriptPath {
				defaultSuffix = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorYellow)).Bold(true).Render(" (DEFAULT)")
			}
			
			// Parse & render model suffix next to each script, cleaning tabs
			modelName := m.ScriptModels[scriptPath]
			modelName = strings.ReplaceAll(modelName, "\t", "")
			modelName = strings.TrimSpace(modelName)
			
			modelSuffix := ""
			if modelName != "" && modelName != "Unknown Model" {
				maxModelLen := contentWidth - 8 - len(baseName) - len(" (DEFAULT)") - 3
				if scriptPath != m.DefaultScriptPath {
					maxModelLen = contentWidth - 8 - len(baseName) - 3
				}
				if maxModelLen > 3 {
					displayModel := modelName
					if len(displayModel) > maxModelLen {
						displayModel = displayModel[:maxModelLen-3] + "..."
					}
					modelSuffix = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render(" (" + displayModel + ")")
				}
			}

			// Clean, identical length prefix regardless of focus
			pointerMarker := " "
			if m.FocusState == FocusScripts && m.SelectedScriptIndex == idx {
				pointerMarker = ">"
			}

			label := fmt.Sprintf("  %s %s %s%s%s", pointerMarker, activeMarker, baseName, defaultSuffix, modelSuffix)
			if m.FocusState == FocusScripts && m.SelectedScriptIndex == idx {
				label = lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color(ColorMauve)).
					Render(label)
			}
			sb.WriteString(label + "\n")
		}
		sb.WriteString("\n")
	}

	// Logs Section
	vp := m.Viewports[svc.ID]
	
	// Dynamic viewport scaling to accommodate scripts list height perfectly inside panel bounds
	vpHeight := vp.Height
	if scriptsSectionHeight > 0 {
		vpHeight = vp.Height - scriptsSectionHeight
		if vpHeight < 3 {
			vpHeight = 3
		}
		vp.Height = vpHeight
	}

	logStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(ColorBorder)).
		Width(vp.Width + 2).
		Height(vpHeight + 2)

	if m.FocusState == FocusViewport {
		logStyle = logStyle.BorderForeground(lipgloss.Color(ColorFocus))
	}

	logsTitle := "📋 LOG STREAMS (Real-time)"
	if m.FocusState == FocusViewport {
		logsTitle += " [SCROLL FOCUS]"
	}
	
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorLavender)).Render(logsTitle) + "\n")
	sb.WriteString(logStyle.Render(vp.View()))

	return sb.String()
}

func (m *Model) renderScriptCreatorPanel(width, height int) string {
	var sb strings.Builder

	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorLavender)).Render("🛠️ LLAMA.CPP SCRIPT CREATOR WIZARD"))
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Italic(true).Render("Configure and generate a custom start_*.sh script dynamically") + "\n\n")

	// Helper to format a field line
	renderField := func(label string, value string, fieldIdx int) string {
		isActive := m.FocusState == FocusScripts && m.CreatorActiveField == fieldIdx
		
		var prefix string
		var labelStyle, valueStyle lipgloss.Style
		
		if isActive {
			prefix = "▶ "
			labelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorMauve))
			valueStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorFocus))
		} else {
			prefix = "  "
			labelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorText))
			valueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext))
		}
		
		paddedLabel := fmt.Sprintf("%-18s", label)
		return prefix + labelStyle.Render(paddedLabel) + " : " + valueStyle.Render(value)
	}

	// 1. Model GGUF Field
	modelVal := "[No models found in ~/llms/models]"
	if len(m.Models) > 0 {
		modelVal = m.Models[m.SelectedModelIndex]
		if m.ModelDropdownExpanded {
			modelVal = "▼ " + modelVal + " (Select below)"
		} else {
			modelVal = "▶ " + modelVal + " [Press Enter to expand]"
		}
	}
	sb.WriteString(renderField("Model GGUF", modelVal, 0) + "\n")

	// Render expandable dropdown if expanded
	if m.ModelDropdownExpanded && len(m.Models) > 0 {
		dropdownBorder := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color(ColorMauve)).
			Padding(0, 1).
			MarginLeft(4).
			Width(width - 14)

		var dropdownLines []string
		
		startIdx := m.DropdownScrollIndex - 2
		if startIdx < 0 {
			startIdx = 0
		}
		endIdx := startIdx + 5
		if endIdx > len(m.Models) {
			endIdx = len(m.Models)
			startIdx = endIdx - 5
			if startIdx < 0 {
				startIdx = 0
			}
		}

		if startIdx > 0 {
			dropdownLines = append(dropdownLines, lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render("  ▲ ..."))
		} else {
			dropdownLines = append(dropdownLines, "")
		}

		maxItemLen := width - 16
		for idx := startIdx; idx < endIdx; idx++ {
			itemText := m.Models[idx]
			if len(itemText) > maxItemLen && maxItemLen > 3 {
				itemText = itemText[:maxItemLen-3] + "..."
			}
			if idx == m.DropdownScrollIndex {
				itemText = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorFocus)).Render("▶ " + itemText)
			} else {
				itemText = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorText)).Render("  " + itemText)
			}
			dropdownLines = append(dropdownLines, itemText)
		}

		if endIdx < len(m.Models) {
			dropdownLines = append(dropdownLines, lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Render("  ▼ ..."))
		} else {
			dropdownLines = append(dropdownLines, "")
		}

		sb.WriteString(dropdownBorder.Render(strings.Join(dropdownLines, "\n")) + "\n")
	}
	sb.WriteString("\n")

	// 2. Context Size
	ctxVal := fmt.Sprintf("◀ %d ▶", ContextSizes[m.SelectedContext])
	sb.WriteString(renderField("Context Size", ctxVal, 1) + "\n\n")

	// 3. GPU Layers (NGL)
	nglVal := fmt.Sprintf("◀ %d ▶", NGLOptions[m.SelectedNGL])
	sb.WriteString(renderField("GPU Layers (NGL)", nglVal, 2) + "\n\n")

	// 4. Parallel Requests
	parallelVal := fmt.Sprintf("◀ %d ▶", ParallelOptions[m.SelectedParallel])
	sb.WriteString(renderField("Parallel Requests", parallelVal, 3) + "\n\n")

	// 5. Batch Size
	batchVal := fmt.Sprintf("◀ %d ▶", BatchOptions[m.SelectedBatch])
	sb.WriteString(renderField("Batch Size", batchVal, 4) + "\n\n")

	// 6. KV Cache Type
	kvVal := fmt.Sprintf("◀ %s ▶", KVCacheOptions[m.SelectedKVCache])
	sb.WriteString(renderField("KV Cache Type", kvVal, 5) + "\n\n")

	// 7. Flash Attention
	faVal := "◀ off ▶"
	if m.FlashAttention {
		faVal = "◀ on ▶"
	}
	sb.WriteString(renderField("Flash Attention", faVal, 6) + "\n\n")

	sb.WriteString("\n")

	// 8. Generate Button
	btnActive := m.FocusState == FocusScripts && m.CreatorActiveField == 7
	btnStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 3).
		MarginLeft(2)
	
	if btnActive {
		btnStyle = btnStyle.
			BorderForeground(lipgloss.Color(ColorGreen)).
			Foreground(lipgloss.Color(ColorGreen)).
			Bold(true)
	} else {
		btnStyle = btnStyle.
			BorderForeground(lipgloss.Color(ColorBorder)).
			Foreground(lipgloss.Color(ColorSubtext))
	}
	
	btnText := "⚡ GENERATE STARTUP SCRIPT"
	sb.WriteString(btnStyle.Render(btnText) + "\n\n")

	// Success / Error Feedback Messages
	if m.CreatorSuccessMsg != "" {
		successStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorGreen)).
			MarginLeft(2)
		sb.WriteString(successStyle.Render("🟢 " + m.CreatorSuccessMsg) + "\n")
	} else if m.CreatorErrorMsg != "" {
		errStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(ColorRed)).
			MarginLeft(2)
		sb.WriteString(errStyle.Render("🔴 " + m.CreatorErrorMsg) + "\n")
	}

	// Guidance tip
	sb.WriteString("\n")
	tipStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Italic(true).MarginLeft(2)
	if m.FocusState == FocusScripts {
		if m.ModelDropdownExpanded {
			sb.WriteString(tipStyle.Render("💡 Use [↑/↓] to scroll GGUF models | Press [Enter] to select | [Esc] to collapse"))
		} else {
			sb.WriteString(tipStyle.Render("💡 Use [←/→] to cycle values | [↑/↓] to navigate fields | [Tab/Esc] to return to normal mode"))
		}
	} else {
		sb.WriteString(tipStyle.Render("💡 Press [Tab] to edit this form"))
	}

	return sb.String()
}

func (m *Model) renderFooter() string {
	var keys []string
	
	if m.SidebarIndex == 0 {
		if m.FocusState == FocusScripts {
			keys = []string{
				"←/→ Select Button",
				"Enter Run Button",
				"Tab Focus Sidebar",
				"R Refresh Probes",
				"Q Quit",
			}
		} else {
			keys = []string{
				"↑/↓ Navigate Sidebar",
				"Tab Focus Buttons",
				"R Refresh Probes",
				"Q Quit",
			}
		}
	} else if m.SidebarIndex == 2 {
		if m.LlamaPanelMode == 1 {
			if m.ModelDropdownExpanded {
				keys = []string{
					"↑/↓ Scroll Models",
					"Enter Select Model",
					"Esc Collapse Dropdown",
					"Q Quit",
				}
			} else {
				keys = []string{
					"↑/↓ Navigate Fields",
					"←/→ Change Option",
					"Enter Generate/Toggle",
					"Tab/Esc Back to Selector",
					"Q Quit",
				}
			}
		} else if len(m.Scripts) > 0 {
			// Context-aware keybindings for Llama Server with scripts selector
			focusToggleMsg := "Tab focus scripts"
			actionText := "Space toggle daemon"
			
			switch m.FocusState {
			case FocusScripts:
				focusToggleMsg = "Tab focus logs"
				actionText = "Enter select script"
			case FocusViewport:
				focusToggleMsg = "Tab focus sidebar"
			}
			
			status := m.Statuses[m.GetActiveServiceID()]
			if m.FocusState != FocusScripts {
				if status == service.StatusRunning || status == service.StatusProbing {
					actionText = "Space stop"
				} else {
					actionText = "Space start"
				}
			}

			if m.FocusState == FocusScripts {
				keys = []string{
					"↑/↓ Navigate Scripts",
					focusToggleMsg,
					actionText,
					"N Create Script",
					"D Make Default",
					"R Refresh",
					"Q Quit",
				}
			} else {
				keys = []string{
					"↑/↓ Navigate/Scroll",
					focusToggleMsg,
					actionText,
					"C Clear Logs",
					"R Refresh",
					"Q Quit",
				}
			}
		} else {
			// Llama server with no scripts
			keys = []string{
				"↑/↓ Navigate Sidebar",
				"N Create Script",
				"R Refresh",
				"Q Quit",
			}
		}
	} else {
		// Key info based on whether sidebar or log is focused
		focusToggleMsg := "Tab focus logs"
		if m.FocusState == FocusViewport {
			focusToggleMsg = "Tab focus sidebar"
		}
		
		status := m.Statuses[m.GetActiveServiceID()]
		actionText := "Space start"
		if status == service.StatusRunning || status == service.StatusProbing {
			actionText = "Space stop"
		}

		keys = []string{
			"↑/↓ Navigate/Scroll",
			focusToggleMsg,
			actionText,
			"C Clear Logs",
			"R Refresh",
			"Q Quit",
		}
	}

	var sb strings.Builder
	for i, key := range keys {
		styledKey := lipgloss.NewStyle().
			Background(lipgloss.Color(ColorBorder)).
			Foreground(lipgloss.Color(ColorText)).
			Padding(0, 1).
			Render(key)
		
		sb.WriteString(styledKey)
		if i < len(keys)-1 {
			sb.WriteString("  ")
		}
	}

	return helpStyle.Render(sb.String())
}
