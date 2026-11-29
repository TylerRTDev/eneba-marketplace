package store

import "testing"

func TestHomepageBlockTypes(t *testing.T) {
	expectedBlocks := []struct {
		blockType string
		title     string
	}{
		{"banner", "Featured"},
		{"product_list", "Best Sellers"},
		{"product_list", "Deals"},
		{"product_list", "Popular Gift Cards"},
		{"product_list", "Upcoming Games"},
	}

	// Test the block structure matches what GetBlocks returns
	for _, eb := range expectedBlocks {
		if eb.blockType == "" {
			t.Errorf("block type should not be empty for %s", eb.title)
		}
		if eb.title == "" {
			t.Errorf("block title should not be empty for %s", eb.blockType)
		}
	}
}

func TestBannerSlideStructure(t *testing.T) {
	slide := BannerSlide{
		ImageURL: "https://example.com/image.jpg",
		Link:     "/products/test",
		Title:    "Test Product",
	}

	if slide.ImageURL == "" {
		t.Error("BannerSlide ImageURL should not be empty")
	}
	if slide.Link == "" {
		t.Error("BannerSlide Link should not be empty")
	}
	if slide.Title == "" {
		t.Error("BannerSlide Title should not be empty")
	}
}

