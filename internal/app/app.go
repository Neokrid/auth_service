package app

import (
	"fmt"
	"log"

	"net/http"

	configs "github.com/Neokrid/auth_service/config"
	app "github.com/Neokrid/auth_service/internal/application"
	"github.com/Neokrid/auth_service/internal/domain/services/token"
	auth "github.com/Neokrid/auth_service/internal/domain/services/user"
	tokenRepo "github.com/Neokrid/auth_service/internal/infrastructure/token"
	"github.com/Neokrid/auth_service/internal/infrastructure/user"
	authHttp "github.com/Neokrid/auth_service/internal/ports/http"
	database "github.com/Neokrid/auth_service/pkg/database/postgres"
	"github.com/Neokrid/auth_service/pkg/logger"
	"github.com/Neokrid/auth_service/pkg/trx"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/context"
)

type Container struct {
	cfg    *configs.Config
	server *http.Server
	dbPool *pgxpool.Pool
}

func New(cfg *configs.Config) *Container {
	return &Container{
		cfg: cfg,
	}
}

func (c *Container) Start(ctx context.Context) error {
	var tx trx.TransactionManager
	var logger logger.Logger
	pool, err := database.NewPostgresPool(ctx, c.cfg.GetDBURL())
	if err != nil {
		return fmt.Errorf("подключение к бд: %w", err)
	}
	c.dbPool = pool

	uRepo := user.NewRepository(c.dbPool)
	tRepo := tokenRepo.NewRepository(c.dbPool)
	uService := auth.NewService(tx, logger, uRepo, c.cfg.Common.Salt)
	tService := token.NewService(c.cfg.Jwt.RefreshTTL, c.cfg.Jwt.AccessTTL, c.cfg.Jwt.JwtSecret, tRepo)
	app := app.NewAuthService(uRepo, tx, logger, uService, tService)
	handler := authHttp.NewAuthHandler(app)

	c.server = c.setupInternalServer(handler)

	go func() {
		log.Printf("Auth сервис запущен на порту %s", c.cfg.HTTP.Port)
		if err := c.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	return nil
}

func (c *Container) setupInternalServer(h *authHttp.AuthHandler) *http.Server {
	r := gin.Default()

	h.Init(r.Group(""))

	return &http.Server{
		Addr:    ":" + c.cfg.HTTP.Port,
		Handler: r,
	}
}
func (c *Container) Stop(ctx context.Context) error {
	log.Println("Остановка auth сервиса")

	if c.dbPool != nil {
		c.dbPool.Close()
	}

	return c.server.Shutdown(ctx)
}
