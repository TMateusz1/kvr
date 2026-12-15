package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kvr/internal/httpapi"
	"kvr/internal/store"
	"kvr/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "loopback IP and port")
	path := flag.String("db", os.Getenv("KVR_DB"), "absolute SQLite filename (overrides KVR_DB and config.toml)")
	container := flag.Bool("container", false, "listen on all IPv4 interfaces inside a container (publish to localhost only)")
	health := flag.Bool("healthcheck", false, "check the local KVR server and exit")
	flag.Parse()
	if *health {
		if err := checkHealth(*addr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(*addr, *path, *container); err != nil {
		log.Fatal(err)
	}
}

func checkHealth(addr string) error {
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get("http://" + addr + "/api/settings")
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("KVR health check: %s", response.Status)
	}
	return nil
}

func run(addr, path string, container bool) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("expected a loopback address like 127.0.0.1:8787")
	}
	if container {
		addr = net.JoinHostPort("0.0.0.0", port)
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	db, err := store.Open(path)
	if err != nil {
		_ = listener.Close()
		return fmt.Errorf("opening KVR data: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Print(err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Handler:           httpapi.New(db, web.Assets()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	log.Printf("KVR at http://%s", listener.Addr())
	go func() { done <- srv.Serve(listener) }()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
