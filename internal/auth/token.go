// Package auth produces OAuth2 bearer tokens via the client_credentials grant
// against the Cognito token endpoint.
package auth

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// TokenConfig is the subset of config needed to mint access tokens.
type TokenConfig struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scope        string
}

// TokenSource returns a caching oauth2.TokenSource using the client_credentials grant.
func TokenSource(cfg TokenConfig) oauth2.TokenSource {
	cc := &clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     cfg.TokenURL,
		Scopes:       []string{cfg.Scope},
		AuthStyle:    oauth2.AuthStyleInHeader, // Cognito expects HTTP Basic auth.
	}
	return cc.TokenSource(context.Background())
}

// FetchToken returns a single access token string (used for the MCP Authorization header).
func FetchToken(ctx context.Context, cfg TokenConfig) (string, error) {
	tok, err := TokenSource(cfg).Token()
	if err != nil {
		return "", fmt.Errorf("fetch client_credentials token: %w", err)
	}
	return tok.AccessToken, nil
}
