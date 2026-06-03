package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ProbeResult represents the outcome of an HTTP probe
type ProbeResult struct {
	ServiceID string
	Port      int
	IsUp      bool
	Latency   time.Duration
	Message   string
}

// ProbeService performs an HTTP probe on the specified service port and path
func ProbeService(serviceID string, port int, path string) ProbeResult {
	if path == "" {
		path = "/"
	} else if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	url := fmt.Sprintf("http://localhost:%d%s", port, path)
	
	// Use a short, snappy timeout for the local service check
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return ProbeResult{
			ServiceID: serviceID,
			Port:      port,
			IsUp:      false,
			Message:   err.Error(),
		}
	}

	// Add standard headers
	req.Header.Set("User-Agent", "local-ai-orbit-prober/1.0")
	req.Header.Set("Accept", "*/*")

	client := &http.Client{}

	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)

	if err != nil {
		// Port might be closed, or connection refused
		return ProbeResult{
			ServiceID: serviceID,
			Port:      port,
			IsUp:      false,
			Message:   "Offline",
		}
	}
	defer resp.Body.Close()

	// If the server responded with any HTTP code, it means the server is online and running
	return ProbeResult{
		ServiceID: serviceID,
		Port:      port,
		IsUp:      true,
		Latency:   latency,
		Message:   fmt.Sprintf("Online (HTTP %d)", resp.StatusCode),
	}
}
