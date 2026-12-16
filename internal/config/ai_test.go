package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAISettingsPersistence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_DATA_HOME", root)
	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if st.AI.Enabled || st.AI.KeySet || st.AI.BaseURL != "https://api.openai.com/v1" {
		t.Fatalf("unexpected defaults: %+v", st.AI)
	}
	provider := AI{Enabled: true, APIKey: "test-secret", Model: "example/model", BaseURL: "https://openrouter.ai/api/v1"}
	if err := st.SaveAI(provider); err != nil {
		t.Fatal(err)
	}
	next := filepath.Join(root, "next.db")
	if err := st.SavePath(next, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	override, err := Load(filepath.Join(root, "override.db"))
	if err != nil {
		t.Fatal(err)
	}
	provider.KeySet = true
	if override.AI != provider {
		t.Fatal("saving the database path lost the configured provider")
	}
	if err := override.SaveAI(AI{Enabled: false, Model: " new ", BaseURL: provider.BaseURL + "/"}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	provider.Enabled = false
	provider.Model = "new"
	if reopened.DBPath != next || reopened.AI != provider {
		t.Fatal("saving AI settings changed the configured path or lost the saved key")
	}
	info, err := os.Stat(st.ConfigPath)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("config should be private: %v", info.Mode().Perm())
	}
}

func TestAIValidationOnLoad(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_DATA_HOME", root)
	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(st.ConfigPath, []byte("[ai]\nenabled = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err = Load("")
	if err != nil || st.AI.Enabled || st.AIWarning == "" {
		t.Fatalf("expected offline study with a warning, got %v, %q", err, st.AIWarning)
	}
	if err := st.SaveAI(AI{Enabled: true, Model: "demo", APIKey: "test"}); err != nil {
		t.Fatal(err)
	}
	if !st.AI.Enabled || st.AIWarning != "" {
		t.Fatal("failed to repair AI settings")
	}
}

func TestInvalidProviderStaysPrivate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_DATA_HOME", root)
	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	bad := AI{Enabled: true, APIKey: "test", Model: "demo", BaseURL: "https://user:password@example.com"}
	if err := writeConfig(st.ConfigPath, config{DBPath: st.DBPath, AI: bad}); err != nil {
		t.Fatal(err)
	}
	st, err = Load("")
	if err != nil || st.AI != (AI{BaseURL: defaultBaseURL}) || st.AIWarning == "" {
		t.Fatal("invalid provider exposed")
	}
	if err := st.SaveAI(AI{Enabled: true, Model: "demo"}); err == nil {
		t.Fatal("reused invalid provider key")
	}
	if err := st.SavePath(filepath.Join(root, "other.db"), func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadOrCreateConfig(st.ConfigPath)
	if err != nil || cfg.AI != bad {
		t.Fatal("database path change lost AI configuration")
	}
}

func TestAIBaseURL(t *testing.T) {
	for _, raw := range []string{"http://127.0.0.1:8080/v1", "http://localhost", "http://[::1]:8000", "https://example.com/v1"} {
		if err := (AI{BaseURL: raw}).validate(); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
	for _, raw := range []string{"http://localhost.example.com", "http://10.0.0.1", "ftp://localhost", "https://user@example.com", "https://example.com?token=test", "https://example.com/#test", "https://", "relative"} {
		if err := (AI{BaseURL: raw}).validate(); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
