package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseOptions(t *testing.T) {
	root := t.TempDir()
	dataDB := filepath.Join(root, "data", "kvr.db")
	envDB := filepath.Join(root, "env", "kvr.db")
	flagDB := filepath.Join(root, "flag", "kvr.db")
	tests := []struct {
		name    string
		env     map[string]string
		args    []string
		want    options
		wantErr bool
	}{
		{
			name: "defaults",
			want: options{addr: "127.0.0.1:8787"},
		},
		{
			name: "env addr and port",
			env:  map[string]string{"KVR_ADDR": "192.168.1.10", "KVR_PORT": "9000"},
			want: options{addr: "192.168.1.10:9000"},
		},
		{
			name: "env addr only",
			env:  map[string]string{"KVR_ADDR": "10.0.0.5"},
			want: options{addr: "10.0.0.5:8787"},
		},
		{
			name: "env port only",
			env:  map[string]string{"KVR_PORT": "3000"},
			want: options{addr: "127.0.0.1:3000"},
		},
		{
			name: "env port minimum",
			env:  map[string]string{"KVR_PORT": "1"},
			want: options{addr: "127.0.0.1:1"},
		},
		{
			name: "env port maximum",
			env:  map[string]string{"KVR_PORT": "65535"},
			want: options{addr: "127.0.0.1:65535"},
		},
		{
			name: "env db",
			env:  map[string]string{"KVR_DB": dataDB},
			want: options{addr: "127.0.0.1:8787", db: dataDB},
		},
		{
			name:    "env db relative",
			env:     map[string]string{"KVR_DB": "data/kvr.db"},
			wantErr: true,
		},
		{
			name:    "env addr malformed ip",
			env:     map[string]string{"KVR_ADDR": "999.300.1.1"},
			wantErr: true,
		},
		{
			name:    "env addr hostname not ip",
			env:     map[string]string{"KVR_ADDR": "localhost"},
			wantErr: true,
		},
		{
			name:    "env addr with port rejected",
			env:     map[string]string{"KVR_ADDR": "127.0.0.1:8787"},
			wantErr: true,
		},
		{
			name:    "env port not decimal",
			env:     map[string]string{"KVR_PORT": "abc"},
			wantErr: true,
		},
		{
			name:    "env port zero",
			env:     map[string]string{"KVR_PORT": "0"},
			wantErr: true,
		},
		{
			name:    "env port negative",
			env:     map[string]string{"KVR_PORT": "-1"},
			wantErr: true,
		},
		{
			name:    "env port above maximum",
			env:     map[string]string{"KVR_PORT": "65536"},
			wantErr: true,
		},
		{
			name:    "env port overflow",
			env:     map[string]string{"KVR_PORT": "99999999999999999999"},
			wantErr: true,
		},
		{
			name:    "env port fractional",
			env:     map[string]string{"KVR_PORT": "8787.5"},
			wantErr: true,
		},
		{
			name: "env ipv6 loopback",
			env:  map[string]string{"KVR_ADDR": "::1"},
			want: options{addr: "[::1]:8787"},
		},
		{
			name: "env ipv6 with port",
			env:  map[string]string{"KVR_ADDR": "2001:db8::1", "KVR_PORT": "9000"},
			want: options{addr: "[2001:db8::1]:9000"},
		},
		{
			name:    "env ipv6 malformed",
			env:     map[string]string{"KVR_ADDR": ":::"},
			wantErr: true,
		},
		{
			name: "container defaults to all interfaces",
			args: []string{"-container"},
			want: options{addr: "0.0.0.0:8787"},
		},
		{
			name: "container keeps env addr",
			env:  map[string]string{"KVR_ADDR": "192.168.1.10"},
			args: []string{"-container"},
			want: options{addr: "192.168.1.10:8787"},
		},
		{
			name: "container with env port",
			env:  map[string]string{"KVR_PORT": "9000"},
			args: []string{"-container"},
			want: options{addr: "0.0.0.0:9000"},
		},
		{
			name: "addr flag overrides env",
			env:  map[string]string{"KVR_ADDR": "10.0.0.5", "KVR_PORT": "9000", "KVR_DB": dataDB},
			args: []string{"-addr", "127.0.0.1:7000"},
			want: options{addr: "127.0.0.1:7000", db: dataDB},
		},
		{
			name: "addr flag overrides invalid env",
			env:  map[string]string{"KVR_ADDR": "not-an-ip", "KVR_PORT": "abc"},
			args: []string{"-addr", "127.0.0.1:7000"},
			want: options{addr: "127.0.0.1:7000"},
		},
		{
			name: "addr flag permits port zero",
			args: []string{"-addr", "127.0.0.1:0"},
			want: options{addr: "127.0.0.1:0"},
		},
		{
			name: "addr flag port zero overrides invalid env port",
			env:  map[string]string{"KVR_PORT": "0"},
			args: []string{"-addr", "0.0.0.0:0"},
			want: options{addr: "0.0.0.0:0"},
		},
		{
			name: "addr flag ipv6",
			args: []string{"-addr", "[::1]:8787"},
			want: options{addr: "[::1]:8787"},
		},
		{
			name:    "addr flag missing port",
			args:    []string{"-addr", "127.0.0.1"},
			wantErr: true,
		},
		{
			name:    "addr flag malformed ip",
			args:    []string{"-addr", "banana:8787"},
			wantErr: true,
		},
		{
			name:    "addr flag port above maximum",
			args:    []string{"-addr", "127.0.0.1:65536"},
			wantErr: true,
		},
		{
			name: "db flag overrides env",
			env:  map[string]string{"KVR_DB": envDB},
			args: []string{"-db", flagDB},
			want: options{addr: "127.0.0.1:8787", db: flagDB},
		},
		{
			name:    "db flag relative",
			args:    []string{"-db", "kvr.db"},
			wantErr: true,
		},
		{
			name: "healthcheck defaults",
			args: []string{"-healthcheck"},
			want: options{addr: "127.0.0.1:8787", health: true},
		},
		{
			name: "healthcheck keeps env bind address",
			env:  map[string]string{"KVR_ADDR": "10.0.0.5", "KVR_PORT": "9000"},
			args: []string{"-healthcheck"},
			want: options{addr: "10.0.0.5:9000", health: true},
		},
		{
			name: "healthcheck with addr flag",
			args: []string{"-healthcheck", "-addr", "127.0.0.1:9999"},
			want: options{addr: "127.0.0.1:9999", health: true},
		},
		{
			name:    "unknown flag",
			args:    []string{"-bogus"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"KVR_ADDR", "KVR_PORT", "KVR_DB"} {
				t.Setenv(key, tt.env[key])
			}
			got, err := parseOptions(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseOptions(%v) = %+v, want error", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseOptions(%v): %v", tt.args, err)
			}
			if got != tt.want {
				t.Fatalf("parseOptions(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}

// t.Setenv alone only makes a variable empty, so unset the keys it restores to test absence.
func TestParseOptionsMissingEnv(t *testing.T) {
	for _, key := range []string{"KVR_ADDR", "KVR_PORT", "KVR_DB"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}
	got, err := parseOptions(nil)
	if err != nil {
		t.Fatalf("parseOptions(nil): %v", err)
	}
	if want := (options{addr: "127.0.0.1:8787"}); got != want {
		t.Fatalf("parseOptions(nil) = %+v, want %+v", got, want)
	}
}
