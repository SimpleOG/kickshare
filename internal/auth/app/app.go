package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	authv1 "github.com/SimpleOG/kickshare/gen/go/kickshare/auth/v1"
	"github.com/SimpleOG/kickshare/internal/auth/adapters/crypto"
	authgrpc "github.com/SimpleOG/kickshare/internal/auth/adapters/grpc"
	authpg "github.com/SimpleOG/kickshare/internal/auth/adapters/postgres"
	"github.com/SimpleOG/kickshare/internal/auth/usecase"
	"github.com/SimpleOG/kickshare/pkg/clock"
	"github.com/SimpleOG/kickshare/pkg/config"
	"github.com/SimpleOG/kickshare/pkg/grpcx"
	"github.com/SimpleOG/kickshare/pkg/idgen"
	"github.com/SimpleOG/kickshare/pkg/logger"
	"github.com/SimpleOG/kickshare/pkg/postgres"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

const readyzPingTimeout = 2 * time.Second

type Config struct {
	config.Common     `mapstructure:",squash"`
	Argon2MaxParallel int           `mapstructure:"argon2_max_parallel"`
	AccessTTL         time.Duration `mapstructure:"access_ttl"`
	RefreshTTL        time.Duration `mapstructure:"refresh_ttl"`
	JWTPrivateKey     string        `mapstructure:"jwt_private_key"`
}

func LoadConfig() (Config, error) {
	l := config.NewLoader("auth")
	l.V().SetDefault("argon2_max_parallel", 0)
	l.V().SetDefault("access_ttl", "15m")
	l.V().SetDefault("refresh_ttl", "720h")
	l.V().SetDefault("jwt_private_key", "")
	var cfg Config
	if err := l.Load(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Весь сервис аутентификации
type App struct {
	cfg   Config
	log   *zap.Logger
	http  *http.Server
	pool  *pgxpool.Pool
	grpc  *grpc.Server
	ready atomic.Bool //прроверка доступности сервиса, атомик чтобы избежать гонки данных
}

func New(cfg Config, ctx context.Context) (*App, error) {
	log, err := logger.New(cfg.LogLevel, cfg.ServiceName, cfg.Env)
	if err != nil {
		return nil, err
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery()) // чтобы не падал процесс , даже если выскочит 500
	// Миграции — ДО создания пула.
	if err := postgres.Migrate(ctx, cfg.PGDSN, authpg.Migrations, "migrations"); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	log.Info("migrations applied")

	pool, err := postgres.New(ctx, postgres.Config{DSN: cfg.PGDSN, MaxConns: cfg.PGMaxConns})
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	log.Info("connected to postgres", zap.Int("max_conns", cfg.PGMaxConns))

	userRepo := authpg.NewUserRepo(pool)

	hasher, err := crypto.NewArgon2Hasher(cfg.Argon2MaxParallel)
	if err != nil {
		return nil, fmt.Errorf("argon2: %w", err)
	}

	ids := idgen.UUIDv7{}
	clk := clock.System

	// use case  сценарии
	registerUC := usecase.NewRegister(userRepo, hasher, ids, clk, log)

	refreshRepo := authpg.NewRefreshRepo(pool)

	issuer, err := crypto.NewIssuer(cfg.JWTPrivateKey, cfg.AccessTTL, cfg.RefreshTTL, log)
	if err != nil {
		return nil, fmt.Errorf("jwt issuer: %w", err)
	}

	loginUC := usecase.NewLogin(userRepo, refreshRepo, hasher, issuer, ids, clk, log)

	grpcSrv := grpcx.NewServer(log)
	authv1.RegisterAuthServiceServer(grpcSrv, authgrpc.NewServer(registerUC, loginUC, log))
	a := &App{cfg: cfg, log: log, pool: pool, grpc: grpcSrv}
	a.grpc = grpcSrv
	a.http = &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	const readyzPingTimeout = 2 * time.Second

	r.GET("/readyz", func(c *gin.Context) {
		if !a.ready.Load() {
			c.String(http.StatusServiceUnavailable, "not ready")
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), readyzPingTimeout)
		defer cancel()

		if err := a.pool.Ping(ctx); err != nil {
			a.log.Warn("readyz: db ping failed", zap.Error(err))
			c.String(http.StatusServiceUnavailable, "db unavailable")
			return
		}
		c.String(http.StatusOK, "ready")
	})

	return a, nil

}
func (a *App) Run(ctx context.Context) error {
	defer func() { _ = a.log.Sync() }() //отправит все логи, если что то сломается

	// группа чтобы обе горутины погасли в случае завершения
	g, ctx := errgroup.WithContext(ctx)

	// две горутины - одна крутит весь сервер, вторая ожидает команды что пора выключаться
	g.Go(func() error {
		a.log.Info("http listening", zap.String("addr", a.cfg.HTTPAddr))
		err := a.http.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})

	g.Go(func() error {
		<-ctx.Done() // ожидает сигнала о завершении
		a.log.Info("shutting down")
		a.ready.Store(false)
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.cfg.ShutdownTimeout)
		defer cancel()

		return a.http.Shutdown(shutdownCtx)
	})

	g.Go(func() error {
		return grpcx.Serve(ctx, a.grpc, a.cfg.GRPCAddr, a.log)
	})
	a.ready.Store(true)
	a.log.Info("started", zap.String("env", a.cfg.Env))

	err := g.Wait()

	a.pool.Close()
	a.log.Info("pool closed")
	a.log.Info("stopped")
	return err

}
