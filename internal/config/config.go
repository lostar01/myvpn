package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Mode          string              `yaml:"mode"`
	Backend       BackendConfig       `yaml:"backend"`
	Proxy         ProxyConfig         `yaml:"proxy"`
	Client        ClientConfig        `yaml:"client"`
	Session       SessionConfig       `yaml:"session"`
	Security      SecurityConfig      `yaml:"security"`
	Tunnel        TunnelConfig        `yaml:"tunnel"`
	Observability ObservabilityConfig `yaml:"observability"`
	Admin         AdminConfig         `yaml:"admin"`
}

type BackendConfig struct {
	Listen string `yaml:"listen"`
}

type ProxyConfig struct {
	TrustedProxies []string `yaml:"trusted_proxies"`
}

type ClientConfig struct {
	ServerAddress string `yaml:"server_address"`
}

type SessionConfig struct {
	MaxIdle time.Duration `yaml:"max_idle"`
}

type SecurityConfig struct {
	PSKHex string `yaml:"psk_hex"`
}

type TunnelConfig struct {
	DeviceName string `yaml:"device_name"`
	MTU        int    `yaml:"mtu"`
}

type ObservabilityConfig struct {
	Listen string `yaml:"listen"`
}

type AdminConfig struct {
	Enabled            bool          `yaml:"enabled"`
	Listen             string        `yaml:"listen"`
	Username           string        `yaml:"username"`
	PasswordHash       string        `yaml:"password_hash"`
	SessionTTL         time.Duration `yaml:"session_ttl"`
	CSRFKey            string        `yaml:"csrf_key"`
	AllowedCIDRs       []string      `yaml:"allowed_cidrs"`
	AllowPublicHealthz bool          `yaml:"allow_public_healthz"`
	SystemdServiceName string        `yaml:"systemd_service_name"`
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse yaml: %w", err)
	}

	applyDefaults(&cfg)
	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func Save(path string, cfg Config) error {
	if err := validate(cfg); err != nil {
		return err
	}
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal yaml: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename temp config: %w", err)
	}
	return nil
}

func HashPassword(raw string) string {
	s := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(s[:])
}

func applyDefaults(cfg *Config) {
	if cfg.Mode == "" {
		cfg.Mode = "server"
	}
	if cfg.Backend.Listen == "" {
		cfg.Backend.Listen = "127.0.0.1:7443"
	}
	if cfg.Session.MaxIdle == 0 {
		cfg.Session.MaxIdle = 10 * time.Minute
	}
	if cfg.Tunnel.DeviceName == "" {
		cfg.Tunnel.DeviceName = "tun0"
	}
	if cfg.Tunnel.MTU == 0 {
		cfg.Tunnel.MTU = 1400
	}
	if cfg.Observability.Listen == "" {
		cfg.Observability.Listen = ":9090"
	}
	if cfg.Admin.Listen == "" {
		cfg.Admin.Listen = ":9091"
	}
	if cfg.Admin.SessionTTL == 0 {
		cfg.Admin.SessionTTL = 8 * time.Hour
	}
	if cfg.Admin.Username == "" {
		cfg.Admin.Username = "admin"
	}
	if cfg.Admin.SystemdServiceName == "" {
		cfg.Admin.SystemdServiceName = "myvpn-server"
	}
}

func validate(cfg Config) error {
	if cfg.Mode != "server" && cfg.Mode != "client" {
		return fmt.Errorf("mode must be either server or client")
	}
	if cfg.Security.PSKHex == "" {
		return fmt.Errorf("security.psk_hex must be set to a 32-byte key in hex")
	}
	b, err := hex.DecodeString(cfg.Security.PSKHex)
	if err != nil {
		return fmt.Errorf("security.psk_hex is invalid hex: %w", err)
	}
	if len(b) != 32 {
		return fmt.Errorf("security.psk_hex must decode to exactly 32 bytes")
	}
	if cfg.Tunnel.MTU < 576 || cfg.Tunnel.MTU > 9000 {
		return fmt.Errorf("tunnel.mtu must be between 576 and 9000")
	}
	if cfg.Mode == "server" && len(cfg.Proxy.TrustedProxies) == 0 {
		return fmt.Errorf("proxy.trusted_proxies must contain at least one CIDR in server mode")
	}
	if cfg.Mode == "client" && cfg.Client.ServerAddress == "" {
		return fmt.Errorf("client.server_address must be set in client mode")
	}
	if cfg.Mode == "server" && cfg.Admin.Enabled {
		if strings.TrimSpace(cfg.Admin.Username) == "" || strings.TrimSpace(cfg.Admin.PasswordHash) == "" {
			return fmt.Errorf("admin.username and admin.password_hash are required when admin.enabled=true")
		}
		if _, err := hex.DecodeString(cfg.Admin.CSRFKey); err != nil || len(cfg.Admin.CSRFKey) < 32 {
			return fmt.Errorf("admin.csrf_key must be a hex string (recommended >= 32 chars)")
		}
	}
	return nil
}
