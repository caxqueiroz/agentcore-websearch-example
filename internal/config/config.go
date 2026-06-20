// Package config loads runtime configuration for the websearch CLI from
// environment variables (typically sourced from terraform outputs).
package config

import (
	"cmp"
	"fmt"
	"os"
	"strconv"
)

// Config holds everything the CLI needs to authenticate and call the gateway.
type Config struct {
	GatewayURL   string
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scope        string
	MaxResults   int
}

// Load reads configuration from environment variables. Required:
// GATEWAY_URL, TOKEN_URL, CLIENT_ID, CLIENT_SECRET, SCOPE.
// Optional: MAX_RESULTS (default 5).
func Load() (Config, error) {
	c := Config{
		GatewayURL:   os.Getenv("GATEWAY_URL"),
		TokenURL:     os.Getenv("TOKEN_URL"),
		ClientID:     os.Getenv("CLIENT_ID"),
		ClientSecret: os.Getenv("CLIENT_SECRET"),
		Scope:        os.Getenv("SCOPE"),
	}

	maxStr := cmp.Or(os.Getenv("MAX_RESULTS"), "5")
	n, err := strconv.Atoi(maxStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid MAX_RESULTS %q: %w", maxStr, err)
	}
	c.MaxResults = n

	var missing []string
	for name, v := range map[string]string{
		"GATEWAY_URL":   c.GatewayURL,
		"TOKEN_URL":     c.TokenURL,
		"CLIENT_ID":     c.ClientID,
		"CLIENT_SECRET": c.ClientSecret,
		"SCOPE":         c.Scope,
	} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env vars: %v", missing)
	}
	return c, nil
}
