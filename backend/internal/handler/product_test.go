package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

func setupProductHandler(t *testing.T) *ProductHandler {
	t.Helper()
	td := setupTestDB(t)
	return NewProductHandler(td.DB)
}

func TestProductList_Success(t *testing.T) {
	h := setupProductHandler(t)
	req := httptest.NewRequest("GET", "/api/products", nil)
	w := httptest.NewRecorder()
	h.List(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var result store.PaginatedProducts
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if result.Total < 1 {
		t.Errorf("expected at least 1 product, got %d", result.Total)
	}
	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
	if result.PerPage != 20 {
		t.Errorf("expected per_page 20, got %d", result.PerPage)
	}
}

func TestProductList_WithFilters(t *testing.T) {
	h := setupProductHandler(t)

	tests := []struct {
		name   string
		query  string
		expect int
	}{
		{"sort by price", "sort=price_asc", 200},
		{"filter by platform", "platform=Steam", 200},
		{"filter by type", "type=games", 200},
		{"page 1 per_page 5", "page=1&per_page=5", 200},
		{"invalid page", "page=-1", 400},
		{"invalid per_page", "per_page=200", 400},
		{"invalid min_price", "min_price=-1", 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/products?"+tt.query, nil)
			w := httptest.NewRecorder()
			h.List(w, req)
			if w.Code != tt.expect {
				t.Errorf("expected %d, got %d: %s", tt.expect, w.Code, w.Body.String())
			}
		})
	}
}

func TestProductGetBySlug_Found(t *testing.T) {
	h := setupProductHandler(t)
	req := httptest.NewRequest("GET", "/api/products/minecraft-java-edition", nil)
	req.SetPathValue("slug", "minecraft-java-edition")
	w := httptest.NewRecorder()
	h.GetBySlug(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var result store.ProductWithOffers
	json.Unmarshal(w.Body.Bytes(), &result)

	if result.Name != "Minecraft: Java Edition" {
		t.Errorf("expected Minecraft, got %s", result.Name)
	}
	if len(result.Offers) == 0 {
		t.Error("expected at least 1 offer")
	}
}

func TestProductGetBySlug_NotFound(t *testing.T) {
	h := setupProductHandler(t)
	req := httptest.NewRequest("GET", "/api/products/nonexistent-product-xyz", nil)
	req.SetPathValue("slug", "nonexistent-product-xyz")
	w := httptest.NewRecorder()
	h.GetBySlug(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestProductGetBySlug_EmptySlug(t *testing.T) {
	h := setupProductHandler(t)
	req := httptest.NewRequest("GET", "/api/products/", nil)
	req.SetPathValue("slug", "")
	w := httptest.NewRecorder()
	h.GetBySlug(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCategories(t *testing.T) {
	h := setupProductHandler(t)
	req := httptest.NewRequest("GET", "/api/categories", nil)
	w := httptest.NewRecorder()
	h.ListCategories(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var cats []store.Category
	json.Unmarshal(w.Body.Bytes(), &cats)
	if len(cats) < 1 {
		t.Error("expected at least 1 category")
	}
}

func TestFilterOptions(t *testing.T) {
	h := setupProductHandler(t)
	req := httptest.NewRequest("GET", "/api/filter-options", nil)
	w := httptest.NewRecorder()
	h.FilterOptions(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var opts struct {
		Platforms []string       `json:"platforms"`
		Regions   []string       `json:"regions"`
		Types     []store.Category `json:"types"`
		Sorts     []struct {
			Value string `json:"value"`
			Label string `json:"label"`
		} `json:"sorts"`
	}
	json.Unmarshal(w.Body.Bytes(), &opts)
	if len(opts.Platforms) == 0 {
		t.Error("expected at least 1 platform")
	}
	if len(opts.Regions) == 0 {
		t.Error("expected at least 1 region")
	}
	if len(opts.Sorts) == 0 {
		t.Error("expected at least 1 sort option")
	}
}