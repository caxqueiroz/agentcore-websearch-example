package search

import (
	"encoding/json"
	"fmt"
)

// Result is a single web search hit returned by the WebSearch tool.
type Result struct {
	Text          string
	URL           string
	Title         string
	PublishedDate string
}

// payload mirrors the JSON document embedded in the tool's text content.
type payload struct {
	ID      string `json:"id"`
	Results []struct {
		Text          string `json:"text"`
		URL           string `json:"url"`
		Title         string `json:"title"`
		PublishedDate string `json:"publishedDate"`
	} `json:"results"`
}

// ParsePayload decodes the JSON string emitted by the WebSearch tool into results.
func ParsePayload(s string) ([]Result, error) {
	var p payload
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return nil, fmt.Errorf("decode web search payload: %w", err)
	}
	results := make([]Result, 0, len(p.Results))
	for _, r := range p.Results {
		results = append(results, Result{
			Text:          r.Text,
			URL:           r.URL,
			Title:         r.Title,
			PublishedDate: r.PublishedDate,
		})
	}
	return results, nil
}
