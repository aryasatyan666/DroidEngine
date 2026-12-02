package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aryasatyan666/DroidEngine/internal/api"
)

const Version = "0.0.1-dev"

func main() {
	socket, err := api.SocketPath()
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("unix", socket)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	if err := os.Chmod(socket, 0600); err != nil {
		listener.Close()
		log.Fatal(err)
	}

	// API status

	mux := http.NewServeMux()

	if err := api.RegisterInstances(mux); err != nil {
		log.Println(err)
		return
	}

	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(api.Status{
			Name:    "DroidEngine",
			Version: Version,
			State:   "running",
			PID:     os.Getpid(),
		})
	})

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Println("================================")
	fmt.Println("      DroidEngine Daemon")
	fmt.Println("================================")
	fmt.Println("Version :", Version)
	fmt.Println("PID     :", os.Getpid())
	fmt.Println("Socket  :", socket)
	fmt.Println("[INFO] API is running.")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	serverError := make(chan error, 1)

	go func() {
		serverError <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		fmt.Println("\n[INFO] Shutting down daemon...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		server.Shutdown(shutdownCtx)

	case err := <-serverError:
		if err != nil && err != http.ErrServerClosed {
			log.Println(err)
		}
	}

	fmt.Println("[INFO] Daemon stopped.")
}
