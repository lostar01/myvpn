package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRequiresTrustedProxiesInServerMode(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	cfg := "mode: server\nbackend:\n  listen: 127.0.0.1:7443\nsecurity:\n  psk_hex: 00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff\n"
	if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := Load(p)
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestLoadRejectsInvalidPSK(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	cfg := "mode: server\nproxy:\n  trusted_proxies:\n    - 127.0.0.1/32\nsecurity:\n  psk_hex: 1234\n"
	if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := Load(p)
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestLoadClientModeRequiresServerAddress(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	cfg := "mode: client\nsecurity:\n  psk_hex: 00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff\n"
	if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := Load(p)
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestAdminEnabledRequiresCredentialsAndCSRF(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	cfg := `mode: server
proxy:
  trusted_proxies:
    - 127.0.0.1/32
security:
  psk_hex: 00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff
admin:
  enabled: true
  username: admin
  password_hash: 240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9
  csrf_key: abcdef0123456789abcdef0123456789
`
	if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if _, err := Load(p); err != nil {
		t.Fatalf("expected valid admin config: %v", err)
	}
}
