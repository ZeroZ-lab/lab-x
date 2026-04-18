package ingest

import "testing"

func TestBuildUploadCompletionWarning(t *testing.T) {
	if got := buildUploadCompletionWarning(3, 0); got != "" {
		t.Fatalf("expected empty warning, got %q", got)
	}
	if got := buildUploadCompletionWarning(3, 2); got == "" {
		t.Fatal("expected partial-completion warning")
	}
}
