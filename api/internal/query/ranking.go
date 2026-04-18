package query

import (
	"sort"
	"time"

	"github.com/zhengjianqiao/lab-x/internal/model"
	"github.com/zhengjianqiao/lab-x/internal/store"
)

const staleThreshold = 90 * 24 * time.Hour

// RankDocuments reranks semantically relevant documents by trust signals.
// Vector search already handled semantic relevance; this rerank promotes
// authoritative, fresh, version-rich documents owned by the requesting team.
func RankDocuments(docs []*model.Document, team string) []*model.Document {
	type rankedDocument struct {
		doc   *model.Document
		score float64
	}

	ranked := make([]rankedDocument, 0, len(docs))
	for _, doc := range docs {
		ranked = append(ranked, rankedDocument{
			doc:   doc,
			score: documentTrustScore(doc, team),
		})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		return ranked[i].score > ranked[j].score
	})

	out := make([]*model.Document, 0, len(ranked))
	for _, item := range ranked {
		out = append(out, item.doc)
	}
	return out
}

// RankAtoms reranks relation-mode candidates using atom confidence plus the
// trust score of the backing document. Confidence captures semantic relevance
// (from LLM assessment), trust captures provenance quality.
func RankAtoms(atoms []*model.KnowledgeAtom, docsByID map[string]*model.Document, team string) []*model.KnowledgeAtom {
	type rankedAtom struct {
		atom  *model.KnowledgeAtom
		score float64
	}

	ranked := make([]rankedAtom, 0, len(atoms))
	for _, atom := range atoms {
		score := 0.50*clamp01(atom.Confidence) + boolFloat(atom.Validated, 0.10)
		if doc, ok := docsByID[atom.DocumentID]; ok {
			score += 0.40 * documentTrustScore(doc, team)
		}
		ranked = append(ranked, rankedAtom{atom: atom, score: score})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		return ranked[i].score > ranked[j].score
	})

	out := make([]*model.KnowledgeAtom, 0, len(ranked))
	for _, item := range ranked {
		out = append(out, item.atom)
	}
	return out
}

func documentTrustScore(doc *model.Document, team string) float64 {
	score := authorityScore(doc.Authority)
	score += freshnessScore(doc)
	score += versionScore(doc.Version)
	score += visibilityScore(doc, team)
	if doc.Status != "published" {
		score -= 0.3
	}
	return clamp01(score / 4.0)
}

func authorityScore(authority string) float64 {
	switch authority {
	case "official":
		return 1.0
	case "imported":
		return 0.7
	default:
		return 0.4
	}
}

func freshnessScore(doc *model.Document) float64 {
	if store.IsStale(doc, staleThreshold) {
		return 0.1
	}

	age := time.Since(doc.UploadedAt)
	switch {
	case age <= 7*24*time.Hour:
		return 1.0
	case age <= 30*24*time.Hour:
		return 0.8
	case age <= 90*24*time.Hour:
		return 0.6
	default:
		return 0.3
	}
}

func versionScore(version int) float64 {
	switch {
	case version >= 5:
		return 1.0
	case version >= 3:
		return 0.8
	case version >= 2:
		return 0.6
	default:
		return 0.4
	}
}

func visibilityScore(doc *model.Document, team string) float64 {
	switch {
	case doc.OwnerTeam == team:
		return 1.0
	case doc.AccessLevel == "team":
		return 0.5
	default:
		return 0.7
	}
}

func boolFloat(b bool, weight float64) float64 {
	if b {
		return weight
	}
	return 0
}

func clamp01(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	default:
		return v
	}
}
