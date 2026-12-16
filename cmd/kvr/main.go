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
	"strings"
	"syscall"
	"time"

	"kvr/internal/httpapi"
	"kvr/internal/store"
	"kvr/web"
)

func main() {
	opts, err := parseOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if opts.health {
		err = checkHealth(healthAddress(opts.addr))
	} else {
		err = run(opts.addr, opts.db)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func checkHealth(addr string) error {
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}}
	response, err := client.Get("http://" + addr + "/api/health")
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("KVR health check: %s", response.Status)
	}
	return nil
}

func run(addr, path string) error {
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
	generated, err := db.BootstrapAdmin(os.Getenv("KVR_ADMIN_PASSWORD"))
	if err != nil {
		_ = listener.Close()
		return fmt.Errorf("initializing admin (KVR_ADMIN_PASSWORD): %w", err)
	}
	if generated != "" {
		log.Printf("Initial password for admin (save it now): %s", generated)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Handler:           httpapi.New(db, web.Assets(), strings.Split(os.Getenv("KVR_ALLOWED_HOSTS"), ",")...),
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
