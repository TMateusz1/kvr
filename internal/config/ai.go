package config

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

const defaultBaseURL = "https://api.openai.com/v1"

// AI stores the provider secret locally. Only its presence is exposed to clients.
type AI struct {
	Enabled bool   `toml:"enabled" json:"enabled"`
	APIKey  string `toml:"api_key" json:"-"`
	Model   string `toml:"model" json:"model"`
	BaseURL string `toml:"base_url" json:"baseURL"`
	KeySet  bool   `toml:"-" json:"keySet"`
}

func (a *AI) normalize() {
	a.APIKey = strings.TrimSpace(a.APIKey)
	a.Model = strings.TrimSpace(a.Model)
	a.BaseURL = strings.TrimSpace(a.BaseURL)
	if a.BaseURL == "" {
		a.BaseURL = defaultBaseURL
	}
	a.BaseURL = strings.TrimRight(a.BaseURL, "/")
	a.KeySet = a.APIKey != ""
}

func (a AI) validate() error {
	if a.Enabled && (a.APIKey == "" || a.Model == "") {
		return errors.New("an API key and model are required to enable AI")
	}
	if strings.ContainsAny(a.APIKey, "\r\n") {
		return errors.New("invalid API key")
	}
	u, err := url.Parse(a.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(a.BaseURL, "?#") {
		return errors.New("enter an AI base URL without credentials, query or fragment")
	}
	local := strings.EqualFold(u.Hostname(), "localhost") || net.ParseIP(u.Hostname()).IsLoopback()
	if u.Scheme != "https" && (!local || u.Scheme != "http") {
		return errors.New("the AI base URL must use HTTPS or local loopback HTTP")
	}
	return nil
}

// SaveAI applies provider settings immediately after a successful disk write.
func (s *Settings) SaveAI(next AI) error {
	next.normalize()
	// Never forward a saved secret to a different endpoint.
	if !next.KeySet && s.AI.KeySet {
		if next.BaseURL == s.AI.BaseURL {
			next.APIKey = s.AI.APIKey
			next.KeySet = true
		} else if next.Enabled {
			return errors.New("enter an API key for the new AI base URL")
		}
	}
	if err := next.validate(); err != nil {
		return err
	}
	if err := writeConfig(s.ConfigPath, config{DBPath: s.NextPath, AI: next, Scheduler: s.Scheduler}); err != nil {
		return err
	}
	s.invalidAI = nil
	s.AIWarning = ""
	s.AI = next
	return nil
}
