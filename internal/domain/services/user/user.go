package auth

import (
	"context"
	"crypto/sha512"
	"fmt"

	errors "github.com/Neokrid/auth_service/common/customErrors"

	"github.com/Neokrid/auth_service/internal/domain/dto/requests"
	"github.com/Neokrid/auth_service/internal/entity"
	"github.com/Neokrid/auth_service/internal/infrastructure/user"
	"github.com/Neokrid/auth_service/pkg/logger"
	"github.com/Neokrid/auth_service/pkg/trx"
	"github.com/google/uuid"
)

type Service struct {
	tx       trx.TransactionManager
	logger   logger.Logger
	userRepo UserRepo
	salt     string
}

func NewService(tx trx.TransactionManager, logger logger.Logger, userRepo UserRepo, salt string) *Service {
	return &Service{
		tx:       tx,
		logger:   logger,
		userRepo: userRepo,
		salt:     salt,
	}
}

func (s *Service) CreateUser(ctx context.Context, credentials requests.RegisterCredentials) (*entity.User, error) {
	user := entity.User{
		Id:       uuid.New(),
		Username: credentials.Username,
		Email:    credentials.Email,
		Password: s.generatePasswordHash(credentials.Password),
	}
	return &user, nil
}

func (s *Service) GetUserByEmail(ctx context.Context, email string, password string) (*entity.User, error) {
	targetEntityUser, ex, err := s.userRepo.GetUser(ctx, user.UserFilter{
		Email: &email,
	})
	if err != nil {
		return nil, err
	}

	if !ex {
		return nil, errors.UserNotFound
	}

	if password != "" {
		if !s.comparePassword(password, targetEntityUser.Password) {
			return nil, errors.IncorrectPassword
		}
	}
	return targetEntityUser, nil
}

func (s *Service) generatePasswordHash(password string) string {
	hash := sha512.New()
	hash.Write([]byte(password))

	return fmt.Sprintf("%x", hash.Sum([]byte(s.salt)))
}

func (s *Service) comparePassword(origin, existed string) bool {
	return s.generatePasswordHash(origin) == existed
}
