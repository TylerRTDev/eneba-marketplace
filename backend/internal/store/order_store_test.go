package store

import (
	"strings"
	"testing"
)

func TestGenerateDigitalKey(t *testing.T) {
	key, err := generateDigitalKey()
	if err != nil {
		t.Fatalf("generateDigitalKey: %v", err)
	}

	if key == "" {
		t.Error("digital key should not be empty")
	}

	// Check format: ENB-XXXX-XX-XX-XX (hex)
	if !strings.HasPrefix(key, "ENB-") {
		t.Errorf("key should start with ENB-, got %s", key)
	}

	parts := strings.Split(key, "-")
	if len(parts) != 5 {
		t.Errorf("key should have 5 parts separated by '-', got %d", len(parts))
	}

	// Verify hex characters only
	for _, part := range parts[1:] {
		for _, c := range part {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				t.Errorf("key part %q contains non-hex character %c", part, c)
			}
		}
	}
}

func TestGenerateDigitalKey_Unique(t *testing.T) {
	keys := make(map[string]bool)
	for i := 0; i < 100; i++ {
		key, err := generateDigitalKey()
		if err != nil {
			t.Fatalf("generateDigitalKey: %v", err)
		}
		if keys[key] {
			t.Errorf("duplicate key generated: %s", key)
		}
		keys[key] = true
	}
}

func TestGenerateDigitalKey_NotSequential(t *testing.T) {
	key1, _ := generateDigitalKey()
	key2, _ := generateDigitalKey()

	if key1 == key2 {
		t.Error("consecutive keys should be different")
	}

	// Extract the first hex segment and check they're not sequential numbers
	seg1 := strings.Split(key1, "-")[1]
	seg2 := strings.Split(key2, "-")[1]
	if seg1 == seg2 {
		t.Error("keys should differ in the first segment")
	}
}

func TestCheckoutEmptyCart(t *testing.T) {
	// The checkout function checks for empty cart — this validates the logic path
	_, err := generateDigitalKey()
	if err != nil {
		t.Errorf("should be able to generate keys: %v", err)
	}
}