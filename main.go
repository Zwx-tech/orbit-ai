package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	
	"local-ai-orbit/config"
	"local-ai-orbit/service"
	"local-ai-orbit/ui"
)

func main() {
	// Initialize configuration
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		fmt.Printf("Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize thread-safe communication channels for TUI message loop
	logChan := make(chan service.LogMsg, 1000)
	statusChan := make(chan service.StatusMsg, 100)

	// Initialize the lifecycle process manager
	mgr := service.NewServiceManager(logChan, statusChan, cfg.GetModelsDir())

	// Set up OS signal notifications for cleanup & signal interception
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		<-sigs
		// Clean up processes gracefully on system interruption/termination
		mgr.StopAll()
		os.Exit(0)
	}()

	// Initialize Bubble Tea application model
	m := ui.NewModel(cfg, mgr, logChan, statusChan)

	// Start Bubble Tea with alternate terminal screen enabled for clean visual boundaries
	p := tea.NewProgram(&m, tea.WithAltScreen())
	
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting local-ai-orbit TUI: %v\n", err)
		mgr.StopAll()
		os.Exit(1)
	}

	// Double check everything is cleaned up on direct normal exit
	mgr.StopAll()
}
