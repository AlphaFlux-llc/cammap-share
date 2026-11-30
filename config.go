package main

import (
	"os"
	"strings"
)

// Config is everything the service reads from its environment. There
// are no config files and no other knobs: PORT, SHARE_DIR, and
// SHARES_OPEN are the whole surface.
type Config struct {
	// Port is the TCP port to listen on (env PORT, default 8080).
	Port string
	// ShareDir is the directory holding one file per share
	// (env SHARE_DIR, default /data). In deployment this is a
	// persistent volume, so shares survive redeploys.
	ShareDir string
	// SharesOpen gates share creation (env SHARES_OPEN, default
	// true). Closing it freezes creation without a redeploy;
	// reads and health keep working.
	SharesOpen bool
}

// LoadConfig reads the environment once at startup.
func LoadConfig() Config {
	cfg := Config{
		Port:       "8080",
		ShareDir:   "/data",
		SharesOpen: true,
	}
	if v := strings.TrimSpace(os.Getenv("PORT")); v != "" {
		cfg.Port = v
	}
	if v := strings.TrimSpace(os.Getenv("SHARE_DIR")); v != "" {
		cfg.ShareDir = v
	}
	if v := strings.TrimSpace(os.Getenv("SHARES_OPEN")); v != "" {
		switch strings.ToLower(v) {
		case "false", "0", "no", "off":
			cfg.SharesOpen = false
		}
	}
	return cfg
}
