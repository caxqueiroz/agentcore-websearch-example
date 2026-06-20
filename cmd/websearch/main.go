// Command websearch runs a single web search query through the AgentCore gateway.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/caxqueiroz/agentcore-websearch-example/internal/auth"
	"github.com/caxqueiroz/agentcore-websearch-example/internal/config"
	"github.com/caxqueiroz/agentcore-websearch-example/internal/search"
)

func main() {
	if err := run(); err != nil {
		slog.Error("websearch failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	flag.Parse()
	query := strings.TrimSpace(strings.Join(flag.Args(), " "))
	if query == "" {
		return fmt.Errorf("usage: websearch <query...>")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := context.Background()

	token, err := auth.FetchToken(ctx, auth.TokenConfig{
		TokenURL:     cfg.TokenURL,
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Scope:        cfg.Scope,
	})
	if err != nil {
		return err
	}

	client := search.NewClient(cfg.GatewayURL, token)
	results, err := client.Search(ctx, query, cfg.MaxResults)
	if err != nil {
		return err
	}

	if len(results) == 0 {
		fmt.Println("no results")
		return nil
	}
	for i, r := range results {
		fmt.Printf("%d. %s\n   %s\n", i+1, r.Title, r.URL)
		if r.PublishedDate != "" {
			fmt.Printf("   published: %s\n", r.PublishedDate)
		}
		fmt.Printf("   %s\n\n", r.Text)
	}
	return nil
}
