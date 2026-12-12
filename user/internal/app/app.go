package app

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/radik-alt/auth_service/platform/grpcx"
	"github.com/radik-alt/auth_service/platform/logger"
	"github.com/radik-alt/auth_service/platform/ops"
	"github.com/radik-alt/auth_service/user/internal/config"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

type App struct {
	cfg        *config.AppConfig
	provider   *serviceProvider
	grpcServer *grpc.Server
	opsServer  *http.Server
}

func NewApp(ctx context.Context, envPath string) (*App, error) {
	cfg, err := config.Load(envPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	a := &App{cfg: cfg, provider: newServiceProvider(cfg)}
	log, err := logger.New(os.Stdout, "user", cfg.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}
	slog.SetDefault(log)

	userHandler, err := a.provider.UserHandler(ctx)
	if err != nil {
		_ = a.provider.Close()
		return nil, fmt.Errorf("init user handler: %w", err)
	}

	a.grpcServer = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcx.UnaryServerRequestID,
			grpcx.UnaryServerLogging,
			grpcx.UnaryServerMetrics,
			grpcx.UnaryServerRecovery,
		),
		grpc.ChainStreamInterceptor(
			grpcx.StreamServerRequestID,
			grpcx.StreamServerLogging,
			grpcx.StreamServerMetrics,
			grpcx.StreamServerRecovery,
		),
	)
	userv1.RegisterUserServiceServer(a.grpcServer, userHandler)
	reflection.Register(a.grpcServer)

	a.opsServer = ops.NewServer(cfg.MetricsAddr)

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	lis, err := net.Listen("tcp", a.cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	errCh := make(chan error, 2)
	go func() { errCh <- a.grpcServer.Serve(lis) }()
	go func() { errCh <- fmt.Errorf("ops server: %w", a.opsServer.ListenAndServe()) }()
	log.Printf("gRPC server started on %s", a.cfg.GRPCAddr)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		a.grpcServer.GracefulStop()
		return a.opsServer.Close()
	}
}

func (a *App) Close() error { return a.provider.Close() }
