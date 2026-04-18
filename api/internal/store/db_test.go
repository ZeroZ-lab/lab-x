package store

import "testing"

func TestFormatEmbedding_Empty(t *testing.T) {
	result := formatEmbedding(nil)
	if result != "" {
		t.Errorf("expected empty string for nil, got %s", result)
	}
	result = formatEmbedding([]float32{})
	if result != "" {
		t.Errorf("expected empty string for empty slice, got %s", result)
	}
}

func TestFormatEmbedding_Single(t *testing.T) {
	result := formatEmbedding([]float32{1.5})
	expected := "[1.500000]"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestFormatEmbedding_Multiple(t *testing.T) {
	result := formatEmbedding([]float32{0.1, 0.2, 0.3})
	if result[0] != '[' || result[len(result)-1] != ']' {
		t.Errorf("expected brackets, got %s", result)
	}
	// Should contain commas
	if len(result) < 10 {
		t.Errorf("expected longer string for 3 floats, got %s", result)
	}
}

func TestFormatEmbedding_NoSQLQuotes(t *testing.T) {
	result := formatEmbedding([]float32{0.5})
	// Should NOT start with single quote (common pgvector mistake)
	if result[0] == '\'' {
		t.Errorf("formatEmbedding should not add SQL quotes, got %s", result)
	}
}
