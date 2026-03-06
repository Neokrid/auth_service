package auth

import (
	"context"

	"github.com/Neokrid/auth_service/internal/entity"
	"github.com/Neokrid/auth_service/internal/infrastructure/user"
)

type UserRepo interface {
	CreateUser(ctx context.Context, item *entity.User) error
	GetUser(ctx context.Context, filter user.UserFilter) (*entity.User, bool, error)
}
