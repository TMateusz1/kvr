package config

import (
	"errors"
	"strings"
)

// Registration gates new accounts behind a shared app token. Only its
// presence is exposed to clients.
type Registration struct {
	RequireToken bool   `toml:"require_token" json:"requireToken"`
	AppToken     string `toml:"app_token" json:"-"`
	TokenSet     bool   `toml:"-" json:"tokenSet"`
}

func (r *Registration) normalize() {
	r.AppToken = strings.TrimSpace(r.AppToken)
	r.TokenSet = r.AppToken != ""
}

func (r Registration) validate() error {
	if r.RequireToken && !r.TokenSet {
		return errors.New("an app token is required to gate registration")
	}
	// Leave room for credentials in the 4 KiB registration request.
	if len(r.AppToken) > 256 {
		return errors.New("app token must be at most 256 bytes")
	}
	if strings.ContainsAny(r.AppToken, "\r\n") {
		return errors.New("invalid app token")
	}
	return nil
}

// SaveRegistration applies gating immediately after a successful disk write.
// An empty token keeps the saved one.
func (s *Settings) SaveRegistration(next Registration) error {
	next.normalize()
	if !next.TokenSet && s.Registration.TokenSet {
		next.AppToken = s.Registration.AppToken
		next.TokenSet = true
	}
	if err := next.validate(); err != nil {
		return err
	}
	cfg := s.diskConfig()
	cfg.Registration = next
	if err := writeConfig(s.ConfigPath, cfg); err != nil {
		return err
	}
	s.Registration = next
	return nil
}
