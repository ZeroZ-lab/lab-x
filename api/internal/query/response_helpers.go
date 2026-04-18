package query

import (
	"github.com/zhengjianqiao/lab-x/internal/model"
	"github.com/zhengjianqiao/lab-x/internal/store"
)

func documentResponseWarnings(docs []*model.Document) []string {
	warnings := []string{}
	for _, doc := range docs {
		if store.IsStale(doc, staleThreshold) {
			warnings = append(warnings, "部分结果包含过期文档，系统已尝试降权处理")
			break
		}
	}
	return warnings
}

func relationResponseWarnings(graphExpanded bool, missingDocs int, staleSources int) (bool, []string) {
	degraded := false
	warnings := []string{}

	if !graphExpanded {
		degraded = true
		warnings = append(warnings, "图扩展失败，本次结果已回退为基础语义检索")
	}
	if missingDocs > 0 {
		degraded = true
		warnings = append(warnings, "部分知识来源缺少完整文档元数据，证据解释可能不完整")
	}
	if staleSources > 0 {
		degraded = true
		warnings = append(warnings, "结果中包含可能过期的来源，系统已尝试降权但仍建议核对原文")
	}

	return degraded, warnings
}

func buildDocumentModeResponse(docs []*model.Document, queryTimeMs int64) model.QueryResponse {
	if len(docs) == 0 {
		return model.QueryResponse{
			Answer:      "没有找到相关文档。",
			Sources:     []model.SourceRef{},
			Mode:        "document",
			QueryTimeMs: queryTimeMs,
		}
	}

	warnings := documentResponseWarnings(docs)
	docsCopy := make([]model.Document, len(docs))
	for i, d := range docs {
		docsCopy[i] = *d
	}
	return model.QueryResponse{
		Documents:   docsCopy,
		Mode:        "document",
		Degraded:    len(warnings) > 0,
		Warnings:    warnings,
		QueryTimeMs: queryTimeMs,
	}
}

func buildRelationModeResponse(answer string, card *model.KnowledgeCard, sources []model.SourceRef, graphExpanded bool, missingDocs int, staleSources int, queryTimeMs int64) model.QueryResponse {
	degraded, warnings := relationResponseWarnings(graphExpanded, missingDocs, staleSources)
	return model.QueryResponse{
		Answer:      answer,
		Card:        card,
		Sources:     sources,
		Mode:        "relation",
		Degraded:    degraded,
		Warnings:    warnings,
		QueryTimeMs: queryTimeMs,
	}
}
