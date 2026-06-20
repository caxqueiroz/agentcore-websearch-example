package search

import "testing"

func TestResolveToolName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		available []string
		want      string
		wantName  string
		wantErr   bool
	}{
		{
			name:      "exact match",
			available: []string{"OtherTool", "WebSearch", "AnotherTool"},
			want:      "WebSearch",
			wantName:  "WebSearch",
		},
		{
			name:      "namespaced suffix match",
			available: []string{"web-search-tool___WebSearch"},
			want:      "WebSearch",
			wantName:  "web-search-tool___WebSearch",
		},
		{
			name:      "exact match preferred over suffix match",
			available: []string{"web-search-tool___WebSearch", "WebSearch"},
			want:      "WebSearch",
			wantName:  "WebSearch",
		},
		{
			name:      "suffix match preferred over contains match",
			available: []string{"WebSearchWrapper", "ns___WebSearch"},
			want:      "WebSearch",
			wantName:  "ns___WebSearch",
		},
		{
			name:      "case-insensitive contains match",
			available: []string{"MyWebsearchService"},
			want:      "WebSearch",
			wantName:  "MyWebsearchService",
		},
		{
			name:      "no match returns error listing available tools",
			available: []string{"Calculator", "Translator"},
			want:      "WebSearch",
			wantErr:   true,
		},
		{
			name:      "empty available list returns error",
			available: []string{},
			want:      "WebSearch",
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveToolName(tc.available, tc.want)
			if tc.wantErr {
				if err == nil {
					t.Errorf("resolveToolName(%v, %q) = %q, nil; want error", tc.available, tc.want, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveToolName(%v, %q) returned unexpected error: %v", tc.available, tc.want, err)
			}
			if got != tc.wantName {
				t.Errorf("resolveToolName(%v, %q) = %q, want %q", tc.available, tc.want, got, tc.wantName)
			}
		})
	}
}
