package main

import (
	"flag"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
)

type options struct {
	addr   string
	db     string
	health bool
}

func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("kvr", flag.ContinueOnError)
	flags.StringVar(&opts.addr, "addr", "", "listen IP:port (overrides KVR_ADDR and KVR_PORT)")
	flags.StringVar(&opts.db, "db", os.Getenv("KVR_DB"), "absolute SQLite filename (overrides KVR_DB and config.toml)")
	container := flags.Bool("container", false, "default to 0.0.0.0 inside Docker (publish to localhost only)")
	flags.BoolVar(&opts.health, "healthcheck", false, "check the configured KVR server and exit")
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if opts.db != "" && !filepath.IsAbs(opts.db) {
		return opts, fmt.Errorf("KVR_DB or -db must name an absolute file path")
	}
	if opts.addr != "" {
		if _, err := netip.ParseAddrPort(opts.addr); err != nil {
			return opts, fmt.Errorf("invalid -addr, expected IP:port: %w", err)
		}
		return opts, nil
	}

	host := os.Getenv("KVR_ADDR")
	if host == "" {
		host = "127.0.0.1"
		if *container {
			host = "0.0.0.0"
		}
	}
	if _, err := netip.ParseAddr(host); err != nil {
		return opts, fmt.Errorf("KVR_ADDR must be an IP without a port, got %q", host)
	}
	port := os.Getenv("KVR_PORT")
	if port == "" {
		port = "8787"
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return opts, fmt.Errorf("KVR_PORT must be between 1 and 65535, got %q", port)
	}
	opts.addr = net.JoinHostPort(host, strconv.FormatUint(n, 10))
	return opts, nil
}

// Probe inside the container even when the listener binds every interface.
func healthAddress(addr string) string {
	host, port, _ := net.SplitHostPort(addr)
	if ip := net.ParseIP(host); ip.IsUnspecified() {
		host = "127.0.0.1"
		if ip.To4() == nil {
			host = "::1"
		}
	}
	return net.JoinHostPort(host, port)
}
