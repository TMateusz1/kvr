package httpapi

import (
	"net"
	"net/http"
	"strings"
)

type proxyHosts map[string]bool

func (hosts proxyHosts) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'")
		w.Header().Set("Cache-Control", "no-store")
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		proxied := hosts[strings.ToLower(host)]
		if !proxied && !isLocalHost(r, host) {
			writeError(w, http.StatusForbidden, "forbidden host")
			return
		}
		// Derive the browser scheme once for origin checks and session cookies.
		r.URL.Scheme = "http"
		if r.TLS != nil || (proxied && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")) {
			r.URL.Scheme = "https"
		}
		if isWriteMethod(r.Method) && !isSameOriginWrite(r) {
			writeError(w, http.StatusForbidden, "cross-origin write rejected")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// Accept loopback names used by Docker port forwarding and the IP that
// received this connection. Never resolve arbitrary Host headers via DNS.
func isLocalHost(r *http.Request, host string) bool {
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	local, _ := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
	return ip != nil && (ip.IsLoopback() || (local != nil && ip.Equal(local.IP)))
}

func isSameOriginWrite(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	return strings.EqualFold(origin, r.URL.Scheme+"://"+r.Host)
}
