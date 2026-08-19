package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	MySQL   MySQLConfig   `yaml:"mysql"`
	Capture CaptureConfig `yaml:"capture"`
	Auth    AuthConfig    `yaml:"auth"`
	Shell   ShellConfig   `yaml:"shell"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type MySQLConfig struct {
	DSN string `yaml:"dsn"`
}

type CaptureConfig struct {
	TimeoutSec int    `yaml:"timeout_sec"`
	UserAgent  string `yaml:"user_agent"`
}

type AuthConfig struct {
	Token     string `yaml:"token"`
	JWTSecret string `yaml:"jwt_secret"`
}

type ShellConfig struct {
	HotkeyToggle  string `yaml:"hotkey_toggle"`
	HotkeyCapture string `yaml:"hotkey_capture"`
}

var global *Config

func Get() *Config {
	return global
}

func Addr() string {
	c := global
	if c == nil {
		return "127.0.0.1:7520"
	}
	host := c.Server.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := c.Server.Port
	if port == 0 {
		port = 7520
	}
	return fmt.Sprintf("%s:%d", host, port)
}

// Load reads config from WORKBENCH_CONFIG, ./config.yaml, or ~/.workbench/config.yaml.
func Load() (*Config, error) {
	paths := []string{}
	if p := os.Getenv("WORKBENCH_CONFIG"); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, "config.yaml")
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".workbench", "config.yaml"))
	}

	var lastErr error
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			lastErr = err
			continue
		}
		cfg := defaultConfig()
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", p, err)
		}
		applyEnv(cfg)
		global = cfg
		return cfg, nil
	}
	if lastErr != nil {
		cfg := defaultConfig()
		applyEnv(cfg)
		global = cfg
		return cfg, nil
	}
	cfg := defaultConfig()
	applyEnv(cfg)
	global = cfg
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		Server:  ServerConfig{Host: "127.0.0.1", Port: 7520},
		MySQL:   MySQLConfig{DSN: "workbench:workbench@tcp(127.0.0.1:3306)/workbench?parseTime=true&charset=utf8mb4&loc=Local"},
		Capture: CaptureConfig{TimeoutSec: 12, UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"},
		Shell: ShellConfig{
			HotkeyToggle:  "Cmd+Shift+W",
			HotkeyCapture: "Cmd+Shift+S",
		},
	}
}

func applyEnv(cfg *Config) {
	if dsn := os.Getenv("WORKBENCH_DSN"); dsn != "" {
		cfg.MySQL.DSN = dsn
	}
	if token := os.Getenv("WORKBENCH_TOKEN"); token != "" {
		cfg.Auth.Token = token
	}
	if secret := os.Getenv("WORKBENCH_JWT_SECRET"); secret != "" {
		cfg.Auth.JWTSecret = secret
	}
}
