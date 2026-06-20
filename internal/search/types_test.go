package search

import "testing"

func TestParsePayload(t *testing.T) {
	payload := `{"id":"824f89d0","results":[` +
		`{"text":"Python 3.13 was released on October 7, 2024.","publishedDate":"2024-10-07","url":"https://example.com/py","title":"Python 3.13"}` +
		`]}`

	got, err := ParsePayload(payload)
	if err != nil {
		t.Fatalf("ParsePayload returned error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d results, want 1", len(got))
	}
	want := Result{
		Text:          "Python 3.13 was released on October 7, 2024.",
		URL:           "https://example.com/py",
		Title:         "Python 3.13",
		PublishedDate: "2024-10-07",
	}
	if got[0] != want {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
}

func TestParsePayloadEmpty(t *testing.T) {
	got, err := ParsePayload(`{"id":"x","results":[]}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d results, want 0", len(got))
	}
}

func TestParsePayloadInvalid(t *testing.T) {
	if _, err := ParsePayload("not json"); err == nil {
		t.Error("expected error for invalid json, got nil")
	}
}
