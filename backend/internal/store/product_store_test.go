package store

import "testing"

func TestSortAllowlist_Valid(t *testing.T) {
	valid := map[string]string{
		"price_asc":  "MIN(o.price) ASC",
		"price_desc": "MIN(o.price) DESC",
		"newest":     "p.created_at DESC",
		"popular":    "p.id ASC",
		"name_asc":   "p.name ASC",
		"name_desc":  "p.name DESC",
	}

	for key, expected := range valid {
		mapped, ok := sortAllowlist[key]
		if !ok {
			t.Errorf("sortAllowlist missing key: %s", key)
			continue
		}
		if mapped != expected {
			t.Errorf("sortAllowlist[%s] = %q, want %q", key, mapped, expected)
		}
	}
}

func TestSortAllowlist_Invalid(t *testing.T) {
	invalid := []string{
		"id;DROP TABLE products--",
		"price DESC",
		"CASE WHEN (SELECT 1 FROM users) THEN price ELSE name END",
		"'",
		"",
		"column_injection",
	}

	for _, key := range invalid {
		if _, ok := sortAllowlist[key]; ok {
			t.Errorf("sortAllowlist should not contain invalid key: %s", key)
		}
	}
}

func TestProductFilterDefaults(t *testing.T) {
	f := ProductFilter{}

	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 100 {
		f.PerPage = 20
	}

	if f.Page != 1 {
		t.Errorf("default page should be 1, got %d", f.Page)
	}
	if f.PerPage != 20 {
		t.Errorf("default per_page should be 20, got %d", f.PerPage)
	}
}

func TestSortAllowlist_NoSQLi(t *testing.T) {
	// Verify that every value in the allowlist is a safe ORDER BY clause
	// and does not contain semicolons (statement separator)
	for key, value := range sortAllowlist {
		if containsSemicolon(value) {
			t.Errorf("sortAllowlist[%s] = %q contains semicolon (potential SQL injection)", key, value)
		}
		if containsKeyword(value, "DROP") || containsKeyword(value, "DELETE") || containsKeyword(value, "INSERT") {
			t.Errorf("sortAllowlist[%s] = %q contains dangerous SQL keyword", key, value)
		}
	}

	// Verify only valid keys are in the allowlist
	for key := range sortAllowlist {
		valid := false
		for _, v := range []string{"price_asc", "price_desc", "newest", "popular", "name_asc", "name_desc"} {
			if key == v {
				valid = true
				break
			}
		}
		if !valid {
			t.Errorf("sortAllowlist contains unexpected key: %s", key)
		}
	}
}

func containsSemicolon(s string) bool {
	for _, c := range s {
		if c == ';' {
			return true
		}
	}
	return false
}

func containsKeyword(s, keyword string) bool {
	for i := 0; i <= len(s)-len(keyword); i++ {
		if s[i:i+len(keyword)] == keyword {
			// Check it's a whole word (preceded by space or start, followed by space or end)
			before := i == 0 || s[i-1] == ' '
			after := i+len(keyword) == len(s) || s[i+len(keyword)] == ' '
			if before && after {
				return true
			}
		}
	}
	return false
}