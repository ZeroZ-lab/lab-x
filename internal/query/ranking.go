package query

import (
	"sort"
	"time"

	"github.com/zhengjianqiao/lab-x/internal/model"
	"github.com/zhengjianqiao/lab-x/internal/store"
)

const staleThreshold = 90 * 24 * time.Hour

// RankDocuments reranks semantically relevant documents using trust signals
// such as authority, freshness, version, and whether the document belongs to
// the requesting team.
func RankDocuments(docs []*model.Document, team string) []*model.Document {
	type rankedDocument struct {
		doc   *model.Document
		score float64
	}

	ranked := make([]rankedDocument, 0, len(docs))
	for i, doc := range docs {
		ranked = append(ranked, rankedDocument{
			doc:   doc,
			score: documentScore(doc, team, i, len(docs)),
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
// trust score of the backing document.
func RankAtoms(atoms []*model.KnowledgeAtom, docsByID map[string]*model.Document, team string) []*model.KnowledgeAtom {
	type rankedAtom struct {
		atom  *model.KnowledgeAtom
		score float64
	}

	ranked := make([]rankedAtom, 0, len(atoms))
	for i, atom := range atoms {
		score := 0.35*semanticScoreFromRank(i, len(atoms)) + 0.45*clamp01(atom.Confidence)
		if atom.Validated {
			score += 0.05
		}
		if doc, ok := docsByID[atom.DocumentID]; ok {
			score += 0.15 * documentTrustScore(doc, team)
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

func documentScore(doc *model.Document, team string, rank, total int) float64 {
	return 0.55*semanticScoreFromRank(rank, total) + 0.45*documentTrustScore(doc, team)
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

func semanticScoreFromRank(rank, total int) float64 {
	if total <= 1 {
		return 1.0
	}
	return 1.0 - (float64(rank) / float64(total-1))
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
