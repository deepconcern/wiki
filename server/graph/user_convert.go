package graph

import (
	"time"

	"github.com/google/uuid"
	"github.com/wyattbarnes/wiki/server/graph/model"
	"github.com/wyattbarnes/wiki/server/internal/db/sqlcgen"
)

func toModelUser(u sqlcgen.User) *model.User {
	return &model.User{
		ID:        uuid.UUID(u.ID.Bytes).String(),
		Username:  u.Username,
		Kind:      toModelUserKind(u.Kind),
		CreatedAt: u.CreatedAt.Time.Format(time.RFC3339),
	}
}

func toModelUserKind(k sqlcgen.UserKind) model.UserKind {
	if k == sqlcgen.UserKindAi {
		return model.UserKindAi
	}
	return model.UserKindHuman
}
