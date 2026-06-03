package service

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"local-ai-orbit/config"
)

// ServiceStatus represents the state of a service
type ServiceStatus int

const (
	StatusStopped ServiceStatus = iota
	StatusProbing
	StatusRunning
	StatusError
)

func (s ServiceStatus) String() string {
	switch s {
	case StatusStopped:
		return "Stopped"
	case StatusProbing:
		return "Probing"
	case StatusRunning:
		return "Running"
	case StatusError:
		return "Error"
	default:
		return "Unknown"
	}
}

// LogMsg represents a log line from a service
type LogMsg struct {
	ServiceID string
	Text      time.Time
	Content   string
}

// StatusMsg represents a status change of a service
type StatusMsg struct {
	ServiceID string
	Status    ServiceStatus
	Error     string
}

// ActiveProcess holds reference to running commands
type ActiveProcess struct {
	Cmd       *exec.Cmd
	Cancel    context.CancelFunc
	StartTime time.Time
}

// ServiceManager handles background execution of service commands
type ServiceManager struct {
	sync.RWMutex
	processes  map[string]*ActiveProcess
	logChan    chan LogMsg
	statusChan chan StatusMsg
	modelsDir  string
}

// NewServiceManager initializes a new manager
func NewServiceManager(logChan chan LogMsg, statusChan chan StatusMsg, modelsDir string) *ServiceManager {
	return &ServiceManager{
		processes:  make(map[string]*ActiveProcess),
		logChan:    logChan,
		statusChan: statusChan,
		modelsDir:  modelsDir,
	}
}

// Start spawns the process for the given service config
func (sm *ServiceManager) Start(cfg config.ServiceConfig) error {
	sm.Lock()
	defer sm.Unlock()

	// Check if already running
	if proc, exists := sm.processes[cfg.ID]; exists {
		if proc.Cmd.Process != nil && proc.Cmd.ProcessState == nil {
			return fmt.Errorf("service %s is already running", cfg.Name)
		}
	}

	// Verify binary exists
	resolvedPath, ok := cfg.CheckBinary()
	if !ok {
		errStr := fmt.Sprintf("binary '%s' not found in PATH", cfg.BinaryPath)
		sm.statusChan <- StatusMsg{
			ServiceID: cfg.ID,
			Status:    StatusError,
			Error:     errStr,
		}
		return fmt.Errorf(errStr)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, resolvedPath, cfg.Args...)
	
	// Inherit environment variables and append/overwrite MODELS variable pointing to modelsDir
	cmd.Env = os.Environ()
	modelsDir := sm.modelsDir
	if modelsDir == "" {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			modelsDir = filepath.Join(homeDir, "llms", "models")
		} else {
			modelsDir = os.TempDir()
		}
	}
	cmd.Env = append(cmd.Env, fmt.Sprintf("MODELS=%s", modelsDir))
	
	// Create a new process group so we can clean up any child processes completely
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Start command execution
	if err := cmd.Start(); err != nil {
		cancel()
		sm.statusChan <- StatusMsg{
			ServiceID: cfg.ID,
			Status:    StatusError,
			Error:     err.Error(),
		}
		return fmt.Errorf("failed to start command: %w", err)
	}

	// Store active process
	sm.processes[cfg.ID] = &ActiveProcess{
		Cmd:       cmd,
		Cancel:    cancel,
		StartTime: time.Now(),
	}

	// Pipe logs in background
	go sm.readPipe(cfg.ID, stdoutPipe)
	go sm.readPipe(cfg.ID, stderrPipe)

	// Wait for process to exit in the background
	go func() {
		sm.statusChan <- StatusMsg{
			ServiceID: cfg.ID,
			Status:    StatusProbing,
		}

		err := cmd.Wait()
		
		sm.Lock()
		delete(sm.processes, cfg.ID)
		sm.Unlock()

		cancel()

		if err != nil {
			// Check if it was killed intentionally
			if ctx.Err() == context.Canceled {
				sm.statusChan <- StatusMsg{
					ServiceID: cfg.ID,
					Status:    StatusStopped,
				}
			} else {
				sm.statusChan <- StatusMsg{
					ServiceID: cfg.ID,
					Status:    StatusError,
					Error:     err.Error(),
				}
			}
		} else {
			sm.statusChan <- StatusMsg{
				ServiceID: cfg.ID,
				Status:    StatusStopped,
			}
		}
	}()

	return nil
}

// Stop terminates the process and its children using process group PGID
func (sm *ServiceManager) Stop(id string) error {
	sm.Lock()
	defer sm.Unlock()

	proc, exists := sm.processes[id]
	if !exists {
		return nil
	}

	// Terminate the entire process group
	if proc.Cmd != nil && proc.Cmd.Process != nil {
		pgid, err := syscall.Getpgid(proc.Cmd.Process.Pid)
		if err == nil {
			// Kill group
			_ = syscall.Kill(-pgid, syscall.SIGTERM)
			
			// Give it a brief moment to shut down gracefully
			time.AfterFunc(500*time.Millisecond, func() {
				_ = syscall.Kill(-pgid, syscall.SIGKILL)
			})
		} else {
			// Fallback to direct kill
			_ = proc.Cmd.Process.Kill()
		}
	}

	proc.Cancel()
	delete(sm.processes, id)
	return nil
}

// StopAll stops all active processes managed by this instance
func (sm *ServiceManager) StopAll() {
	sm.Lock()
	ids := make([]string, 0, len(sm.processes))
	for id := range sm.processes {
		ids = append(ids, id)
	}
	sm.Unlock()

	for _, id := range ids {
		_ = sm.Stop(id)
	}
}

// GetProcessInfo returns start time and active state
func (sm *ServiceManager) GetProcessInfo(id string) (time.Time, bool) {
	sm.RLock()
	defer sm.RUnlock()
	proc, exists := sm.processes[id]
	if !exists {
		return time.Time{}, false
	}
	return proc.StartTime, true
}

func (sm *ServiceManager) readPipe(id string, pipe io.ReadCloser) {
	defer pipe.Close()
	scanner := bufio.NewScanner(pipe)
	for scanner.Scan() {
		text := scanner.Text()
		sm.logChan <- LogMsg{
			ServiceID: id,
			Text:      time.Now(),
			Content:   text,
		}
	}
}
