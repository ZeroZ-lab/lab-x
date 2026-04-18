package ingest

import "github.com/zhengjianqiao/lab-x/internal/model"

func newUploadedDocument(title, filename, text, contentHash, team string) *model.Document {
	accessLevel := "team"
	if team == "" {
		team = "default"
	}

	return &model.Document{
		Title:       title,
		Filename:    filename,
		Content:     text,
		Version:     1,
		Authority:   "imported",
		OwnerTeam:   team,
		AccessLevel: accessLevel,
		ContentHash: contentHash,
	}
}
