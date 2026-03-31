package shortener

import (
	"testing"
)

func TestGenerate_Length(t *testing.T) {
	url := "https://example.com"
	result := Generate(url)
	if len(result) != 10 {
		t.Errorf("expected length 10, got %d", len(result))
	}
}

func TestGenerate_ValidChars(t *testing.T) {
	url := "https://example.com/some/path"
	result := Generate(url)
	for _, ch := range result {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			t.Errorf("invalid character in short url: %c", ch)
		}
	}
}

func TestGenerate_Deterministic(t *testing.T) {
	url := "https://example.com"
	r1 := Generate(url)
	r2 := Generate(url)
	if r1 != r2 {
		t.Errorf("expected same result for same input, got %s and %s", r1, r2)
	}
}

func TestGenerate_DifferentURLs(t *testing.T) {
	r1 := Generate("https://example.com")
	r2 := Generate("https://google.com")
	if r1 == r2 {
		t.Error("expected different results for different urls")
	}
}

func TestGenerateWithSalt(t *testing.T) {
	url := "https://example.com"
	r1 := Generate(url)
	r2 := GenerateWithSalt(url, 1)
	if r1 == r2 {
		t.Error("expected different result with salt")
	}
	if len(r2) != 10 {
		t.Errorf("expected length 10, got %d", len(r2))
	}
}
