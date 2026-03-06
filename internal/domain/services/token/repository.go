package token

import (
	"context"

	"github.com/Neokrid/auth_service/internal/entity"
	"github.com/google/uuid"
)

type tokenRepo interface {
	Create(ctx context.Context, token *entity.RefreshToken) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.RefreshToken, bool, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
