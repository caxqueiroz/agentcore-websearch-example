package search

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const toolName = "WebSearch"

// bearerTransport injects a static bearer token on every request.
type bearerTransport struct {
	token string
	base  http.RoundTripper
}

func (t *bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

// Client calls the AgentCore gateway's WebSearch tool over MCP streamable HTTP.
type Client struct {
	gatewayURL string
	httpClient *http.Client
}

// NewClient builds a search client bound to a gateway URL and bearer token.
func NewClient(gatewayURL, token string) *Client {
	return &Client{
		gatewayURL: gatewayURL,
		httpClient: &http.Client{
			Transport: &bearerTransport{token: token, base: http.DefaultTransport},
		},
	}
}

// resolveToolName returns the element of available that best matches want.
//
// Preference order:
//  1. Exact match (available element == want).
//  2. Suffix match: element ends with "___"+want (AgentCore gateway namespacing).
//  3. Case-insensitive substring match: strings.Contains(lower(element), lower(want)).
//
// Returns an error naming all available tools when no element matches.
func resolveToolName(available []string, want string) (string, error) {
	suffix := "___" + want
	wantLower := strings.ToLower(want)

	var suffixMatch, containsMatch string

	for _, name := range available {
		if name == want {
			return name, nil
		}
		if suffixMatch == "" && strings.HasSuffix(name, suffix) {
			suffixMatch = name
		}
		if containsMatch == "" && strings.Contains(strings.ToLower(name), wantLower) {
			containsMatch = name
		}
	}

	if suffixMatch != "" {
		return suffixMatch, nil
	}
	if containsMatch != "" {
		return containsMatch, nil
	}

	return "", fmt.Errorf("tool %q not found in available tools: %v", want, available)
}

// Search runs one web search query and returns parsed results.
func (c *Client) Search(ctx context.Context, query string, maxResults int) ([]Result, error) {
	if len(query) > 200 {
		return nil, fmt.Errorf("query exceeds 200 character limit (%d)", len(query))
	}

	transport := &mcp.StreamableClientTransport{
		Endpoint:   c.gatewayURL,
		HTTPClient: c.httpClient,
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "websearch-cli", Version: "0.1.0"}, nil)

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to gateway: %w", err)
	}
	defer session.Close()

	listRes, err := session.ListTools(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("list tools: %w", err)
	}
	names := make([]string, 0, len(listRes.Tools))
	for _, t := range listRes.Tools {
		names = append(names, t.Name)
	}
	resolved, err := resolveToolName(names, toolName)
	if err != nil {
		return nil, fmt.Errorf("resolve tool name: %w", err)
	}

	args := map[string]any{"query": query}
	if maxResults > 0 {
		args["maxResults"] = maxResults
	}

	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      resolved,
		Arguments: args,
	})
	if err != nil {
		return nil, fmt.Errorf("call %s tool: %w", resolved, err)
	}
	if res.IsError {
		return nil, fmt.Errorf("%s tool returned an error result", resolved)
	}

	for _, content := range res.Content {
		if tc, ok := content.(*mcp.TextContent); ok {
			return ParsePayload(tc.Text)
		}
	}
	return nil, fmt.Errorf("no text content in %s result", resolved)
}
