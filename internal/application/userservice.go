package auth

import (
	"context"

	"github.com/Neokrid/auth_service/internal/domain/dto/requests"
	"github.com/Neokrid/auth_service/internal/entity"
)

type userService interface {
	CreateUser(ctx context.Context, credentials requests.RegisterCredentials) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string, password string) (*entity.User, error)
}
