package handler

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

type ProductHandler struct {
	store *store.ProductStore
}

func NewProductHandler(db *sql.DB) *ProductHandler {
	return &ProductHandler{
		store: store.NewProductStore(db),
	}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filter := store.ProductFilter{
		Platform: q.Get("platform"),
		Region:   q.Get("region"),
		Type:     q.Get("type"),
		Sort:     q.Get("sort"),
	}

	if minPrice := q.Get("min_price"); minPrice != "" {
		if v, err := strconv.ParseFloat(minPrice, 64); err == nil && v >= 0 {
			filter.MinPrice = v
		} else {
			respondError(w, "invalid min_price", http.StatusBadRequest)
			return
		}
	}

	if maxPrice := q.Get("max_price"); maxPrice != "" {
		if v, err := strconv.ParseFloat(maxPrice, 64); err == nil && v >= 0 {
			filter.MaxPrice = v
		} else {
			respondError(w, "invalid max_price", http.StatusBadRequest)
			return
		}
	}

	if page := q.Get("page"); page != "" {
		if v, err := strconv.Atoi(page); err == nil && v > 0 {
			filter.Page = v
		} else {
			respondError(w, "invalid page", http.StatusBadRequest)
			return
		}
	}

	if perPage := q.Get("per_page"); perPage != "" {
		if v, err := strconv.Atoi(perPage); err == nil && v > 0 && v <= 100 {
			filter.PerPage = v
		} else {
			respondError(w, "invalid per_page (max 100)", http.StatusBadRequest)
			return
		}
	}

	result, err := h.store.List(filter)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *ProductHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		respondError(w, "slug is required", http.StatusBadRequest)
		return
	}

	product, err := h.store.GetBySlug(slug)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	if product == nil {
		respondError(w, "product not found", http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.store.ListCategories()
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, categories)
}

type filterOptions struct {
	Platforms []string           `json:"platforms"`
	Regions   []string           `json:"regions"`
	Types     []store.Category   `json:"types"`
	Sorts     []sortOption       `json:"sorts"`
}

type sortOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func (h *ProductHandler) FilterOptions(w http.ResponseWriter, r *http.Request) {
	platforms, err := h.store.ListPlatforms()
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	regions, err := h.store.ListRegions()
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	types, err := h.store.ListCategories()
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	sorts := []sortOption{
		{Value: "price_asc", Label: "Price: Low to High"},
		{Value: "price_desc", Label: "Price: High to Low"},
		{Value: "newest", Label: "Date: Newest First"},
		{Value: "popular", Label: "Popularity: Most popular"},
		{Value: "name_asc", Label: "Alphabet: A-Z"},
		{Value: "name_desc", Label: "Alphabet: Z-A"},
	}

	respondJSON(w, http.StatusOK, &filterOptions{
		Platforms: platforms,
		Regions:   regions,
		Types:     types,
		Sorts:     sorts,
	})
}

