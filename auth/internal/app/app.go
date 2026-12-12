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

	"github.com/radik-alt/auth_service/auth/internal/config"
	pb "github.com/radik-alt/auth_service/auth/pkg/auth/v1"
	"github.com/radik-alt/auth_service/platform/grpcx"
	"github.com/radik-alt/auth_service/platform/logger"
	"github.com/radik-alt/auth_service/platform/ops"
)

type App struct {
	cfg        *config.Config
	provider   *serviceProvider
	grpcServer *grpc.Server
	opsServer  *http.Server
}

func NewApp(ctx context.Context, envPath string) (*App, error) {
	cfg, err := config.Load(envPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	lg, err := logger.New(os.Stdout, "auth", cfg.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}
	slog.SetDefault(lg)

	a := &App{cfg: cfg, provider: newServiceProvider(cfg)}

	authHandler, err := a.provider.AuthHandler(ctx)
	if err != nil {
		return nil, fmt.Errorf("init auth handler: %w", err)
	}

	a.grpcServer = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcx.UnaryServerRequestID,
			grpcx.UnaryServerLogging,
			grpcx.UnaryServerMetrics,
			grpcx.UnaryServerRecovery,
		),
	)
	pb.RegisterAuthServiceServer(a.grpcServer, authHandler)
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
