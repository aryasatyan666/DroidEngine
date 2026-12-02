package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Struktur respons daemon
type Status struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	State   string `json:"state"`
	PID     int    `json:"pid"`
}

// Lokasi Unix Socket
func SocketPath() (string, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")

	if dir == "" {
		return "", fmt.Errorf("XDG_RUNTIME_DIR is unavailable")
	}

	dir = filepath.Join(dir, "droidengine")

	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(dir, "droidengine.sock"), nil
}

// Mengambil status daemon
func GetStatus() (Status, error) {
	var status Status

	socket, err := SocketPath()
	if err != nil {
		return status, err
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   3 * time.Second,
	}

	response, err := client.Get("http://localhost/status")
	if err != nil {
		return status, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return status, fmt.Errorf("HTTP status: %s", response.Status)
	}

	err = json.NewDecoder(response.Body).Decode(&status)

	return status, err
}
