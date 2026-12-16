package httpapi

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

// Bound the number of local speech processes even during rapid card changes.
var speechSlots = make(chan struct{}, 2)

func (s *server) speech(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if runtime.GOOS != "darwin" || !net.ParseIP(host).IsLoopback() {
		writeError(w, http.StatusNotFound, "local speech unavailable")
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	// Keep input literal. The macOS speech engine accepts embedded [[commands]].
	if strings.TrimSpace(in.Text) == "" || utf8.RuneCountInString(in.Text) > 2000 || strings.Contains(in.Text, "[[") || strings.ContainsRune(in.Text, 0) {
		writeError(w, http.StatusBadRequest, "unsupported speech text")
		return
	}
	select {
	case speechSlots <- struct{}{}:
		defer func() { <-speechSlots }()
	default:
		writeError(w, http.StatusTooManyRequests, "speech busy")
		return
	}
	dir, err := os.MkdirTemp("", "kvr-speech-*")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "speech unavailable")
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "speech.wav")
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/say", "-v", "Ewa (Premium)", "-o", path, "--data-format=LEI16", "-f", "-")
	cmd.Stdin = strings.NewReader(in.Text)
	if err := cmd.Run(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "speech unavailable")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "audio/wav")
	http.ServeFile(w, r, path)
}
