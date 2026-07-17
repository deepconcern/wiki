package graph

import (
	"time"

	"github.com/google/uuid"
	"github.com/wyattbarnes/wiki/server/graph/model"
	"github.com/wyattbarnes/wiki/server/internal/db/sqlcgen"
)

func toModelPage(p sqlcgen.Page) *model.Page {
	return &model.Page{
		ID:        uuid.UUID(p.ID.Bytes).String(),
		Slug:      p.Slug,
		Title:     p.Title,
		Content:   string(p.Content),
		CreatedAt: p.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt: p.UpdatedAt.Time.Format(time.RFC3339),
	}
}
