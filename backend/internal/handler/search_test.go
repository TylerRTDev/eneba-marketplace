package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

func setupSearchHandler(t *testing.T) *SearchHandler {
	t.Helper()
	td := setupTestDB(t)
	return NewSearchHandler(td.DB)
}

func TestSearch_FuzzyMatch(t *testing.T) {
	h := setupSearchHandler(t)

	tests := []struct {
		query    string
		minHits  int
		name     string
	}{
		{"minecraft", 1, "exact match"},
		{"minecraf", 1, "typo match"},
		{"craf", 1, "partial match"},
		{"stardew", 1, "exact lower"},
		{"portal", 1, "exact"},
		{"nonexistentproductxyz", 0, "no match"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/search?q="+tt.query, nil)
			w := httptest.NewRecorder()
			h.Search(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
			}

			var results []store.SearchResult
			json.Unmarshal(w.Body.Bytes(), &results)
			if len(results) < tt.minHits {
				t.Errorf("expected at least %d hits for %q, got %d", tt.minHits, tt.query, len(results))
			}
		})
	}
}

func TestSearch_EmptyQuery(t *testing.T) {
	h := setupSearchHandler(t)
	req := httptest.NewRequest("GET", "/api/search", nil)
	w := httptest.NewRecorder()
	h.Search(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty query, got %d", w.Code)
	}
}

func TestSearch_ResultsFormat(t *testing.T) {
	h := setupSearchHandler(t)
	req := httptest.NewRequest("GET", "/api/search?q=minecraft", nil)
	w := httptest.NewRecorder()
	h.Search(w, req)

	var results []store.SearchResult
	json.Unmarshal(w.Body.Bytes(), &results)

	if len(results) == 0 {
		t.Fatal("expected results")
	}

	result := results[0]
	if result.Name == "" {
		t.Error("result name should not be empty")
	}
	if result.Slug == "" {
		t.Error("result slug should not be empty")
	}
	if result.Similarity <= 0 {
		t.Errorf("similarity should be > 0, got %f", result.Similarity)
	}
}