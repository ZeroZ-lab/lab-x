package ingest

import "testing"

func TestNewUploadedDocument_UsesSaferDefaults(t *testing.T) {
	doc := newUploadedDocument("Runbook", "runbook.md", "hello", "hash", "platform")

	if doc.AccessLevel != "team" {
		t.Fatalf("expected team access by default, got %s", doc.AccessLevel)
	}
	if doc.Authority != "imported" {
		t.Fatalf("expected imported authority by default, got %s", doc.Authority)
	}
	if doc.Version != 1 {
		t.Fatalf("expected version 1 for new document, got %d", doc.Version)
	}
	if doc.OwnerTeam != "platform" {
		t.Fatalf("expected owner team platform, got %s", doc.OwnerTeam)
	}
}

func TestNewUploadedDocument_FallsBackToDefaultTeam(t *testing.T) {
	doc := newUploadedDocument("Runbook", "runbook.md", "hello", "hash", "")

	if doc.OwnerTeam != "default" {
		t.Fatalf("expected default owner team, got %s", doc.OwnerTeam)
	}
	if doc.AccessLevel != "team" {
		t.Fatalf("expected team access by default, got %s", doc.AccessLevel)
	}
}
