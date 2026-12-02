package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aryasatyan666/DroidEngine/internal/instance"
)

type InstanceRequest struct {
	Name string `json:"name"`
	CPU  int    `json:"cpu"`
	RAM  int    `json:"ram"`
}

// Menangani error instance
func instanceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, instance.ErrInvalidName),
		errors.Is(err, instance.ErrResource):
		http.Error(w, err.Error(), http.StatusBadRequest)

	case errors.Is(err, instance.ErrDuplicate),
		errors.Is(err, instance.ErrState):
		http.Error(w, err.Error(), http.StatusConflict)

	case errors.Is(err, instance.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)

	default:
		http.Error(w, "Internal server error", 500)
	}
}

// Mendaftarkan endpoint API
func RegisterInstances(mux *http.ServeMux) error {
	manager, err := instance.NewManager()
	if err != nil {
		return err
	}

	// List instance
	mux.HandleFunc("GET /instances", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(manager.List())
	})

	// Create instance
	mux.HandleFunc("POST /instances", func(w http.ResponseWriter, r *http.Request) {
		var request InstanceRequest

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}

		item, err := manager.Create(
			request.Name,
			request.CPU,
			request.RAM,
		)

		if err != nil {
			instanceError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(item)
	})

	// Configure instance
	mux.HandleFunc("PUT /instances/{name}", func(w http.ResponseWriter, r *http.Request) {
		var request InstanceRequest

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}

		item, err := manager.Configure(
			r.PathValue("name"),
			request.CPU,
			request.RAM,
		)

		if err != nil {
			instanceError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(item)
	})

	// Delete instance
	mux.HandleFunc("DELETE /instances/{name}", func(w http.ResponseWriter, r *http.Request) {
		err := manager.Delete(r.PathValue("name"))

		if err != nil {
			instanceError(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	return nil
}

// Komunikasi CLI dengan daemon
func instanceRequest(method, path string, body io.Reader, result any) error {
	socket, err := SocketPath()
	if err != nil {
		return err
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

	request, err := http.NewRequest(
		method,
		"http://localhost"+path,
		body,
	)

	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode >= 300 {
		message, _ := io.ReadAll(
			io.LimitReader(response.Body, 4096),
		)

		return fmt.Errorf("%s", strings.TrimSpace(string(message)))
	}

	if result == nil {
		return nil
	}

	return json.NewDecoder(response.Body).Decode(result)
}

func CreateInstance(name string, cpu, ram int) (instance.Instance, error) {
	var result instance.Instance

	data, err := json.Marshal(InstanceRequest{
		Name: name,
		CPU:  cpu,
		RAM:  ram,
	})

	if err != nil {
		return result, err
	}

	err = instanceRequest(
		"POST", "/instances",
		bytes.NewReader(data), &result,
	)

	return result, err
}

func ListInstances() ([]instance.Instance, error) {
	var result []instance.Instance

	err := instanceRequest(
		"GET", "/instances", nil, &result,
	)

	return result, err
}

func ConfigureInstance(name string, cpu, ram int) (instance.Instance, error) {
	var result instance.Instance

	data, err := json.Marshal(InstanceRequest{
		CPU: cpu,
		RAM: ram,
	})

	if err != nil {
		return result, err
	}

	err = instanceRequest(
		"PUT",
		"/instances/"+url.PathEscape(name),
		bytes.NewReader(data),
		&result,
	)

	return result, err
}

func DeleteInstance(name string) error {
	return instanceRequest(
		"DELETE",
		"/instances/"+url.PathEscape(name),
		nil,
		nil,
	)
}
