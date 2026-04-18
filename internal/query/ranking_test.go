package query

import (
	"testing"
	"time"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

func TestRankDocuments_PrefersTrustedDocuments(t *testing.T) {
	now := time.Now()
	docs := []*model.Document{
		{
			ID:          "community-new",
			Authority:   "community",
			AccessLevel: "public",
			OwnerTeam:   "other",
			Status:      "published",
			Version:     1,
			UploadedAt:  now,
		},
		{
			ID:          "official-team",
			Authority:   "official",
			AccessLevel: "team",
			OwnerTeam:   "alpha",
			Status:      "published",
			Version:     3,
			UploadedAt:  now.Add(-24 * time.Hour),
		},
	}

	ranked := RankDocuments(docs, "alpha")
	if ranked[0].ID != "official-team" {
		t.Fatalf("expected trusted team document first, got %s", ranked[0].ID)
	}
}

func TestRankDocuments_DemotesStaleResults(t *testing.T) {
	now := time.Now()
	docs := []*model.Document{
		{
			ID:          "stale-official",
			Authority:   "official",
			AccessLevel: "team",
			OwnerTeam:   "alpha",
			Status:      "published",
			Version:     4,
			UploadedAt:  now.Add(-120 * 24 * time.Hour),
		},
		{
			ID:          "fresh-imported",
			Authority:   "imported",
			AccessLevel: "team",
			OwnerTeam:   "alpha",
			Status:      "published",
			Version:     2,
			UploadedAt:  now.Add(-24 * time.Hour),
		},
	}

	ranked := RankDocuments(docs, "alpha")
	if ranked[0].ID != "fresh-imported" {
		t.Fatalf("expected stale document to be demoted, got %s first", ranked[0].ID)
	}
}

func TestRankAtoms_PrefersValidatedAtomsBackedByTrustedDocuments(t *testing.T) {
	now := time.Now()
	docs := map[string]*model.Document{
		"official": {
			ID:          "official",
			Authority:   "official",
			AccessLevel: "team",
			OwnerTeam:   "alpha",
			Status:      "published",
			Version:     4,
			UploadedAt:  now.Add(-6 * time.Hour),
		},
		"community": {
			ID:          "community",
			Authority:   "community",
			AccessLevel: "public",
			OwnerTeam:   "other",
			Status:      "published",
			Version:     1,
			UploadedAt:  now.Add(-6 * time.Hour),
		},
	}

	atoms := []*model.KnowledgeAtom{
		{ID: "a", Confidence: 0.88, DocumentID: "community"},
		{ID: "b", Confidence: 0.83, Validated: true, DocumentID: "official"},
	}

	ranked := RankAtoms(atoms, docs, "alpha")
	if ranked[0].ID != "b" {
		t.Fatalf("expected trusted validated atom first, got %s", ranked[0].ID)
	}
}

func TestRankAtoms_DemotesAtomsWithoutTrustedBackingDocument(t *testing.T) {
	now := time.Now()
	docs := map[string]*model.Document{
		"fresh": {
			ID:          "fresh",
			Authority:   "official",
			AccessLevel: "team",
			OwnerTeam:   "alpha",
			Status:      "published",
			Version:     3,
			UploadedAt:  now.Add(-2 * time.Hour),
		},
	}

	atoms := []*model.KnowledgeAtom{
		{ID: "no-doc", Confidence: 0.9, DocumentID: ""},
		{ID: "with-doc", Confidence: 0.82, DocumentID: "fresh"},
	}

	ranked := RankAtoms(atoms, docs, "alpha")
	if ranked[0].ID != "with-doc" {
		t.Fatalf("expected atom with trusted backing document first, got %s", ranked[0].ID)
	}
}
