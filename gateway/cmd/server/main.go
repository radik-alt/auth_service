package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	authpb "github.com/radik-alt/auth_service/auth/pkg/auth/v1"
	"github.com/radik-alt/auth_service/gateway/internal/client"
	"github.com/radik-alt/auth_service/gateway/internal/config"
	"github.com/radik-alt/auth_service/gateway/internal/middleware"
	"github.com/radik-alt/auth_service/gateway/internal/upload"
	"github.com/radik-alt/auth_service/platform/grpcx"
	"github.com/radik-alt/auth_service/platform/logger"
	"github.com/radik-alt/auth_service/platform/ops"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(".env")
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	lg, err := logger.New(os.Stdout, "gateway", cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	slog.SetDefault(lg)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(grpcx.UnaryClientRequestID),
		grpc.WithChainStreamInterceptor(grpcx.StreamClientRequestID),
	}
	authConn, err := grpc.NewClient(cfg.AuthGRPCAddr, opts...)
	if err != nil {
		return fmt.Errorf("auth grpc client: %w", err)
	}
	defer func() {
		if err := authConn.Close(); err != nil {
			slog.Error("close grpc connection", "error", err)
		}
	}()

	userConn, err := grpc.NewClient(cfg.UserGRPCAddr, opts...)
	if err != nil {
		return fmt.Errorf("user grpc client: %w", err)
	}
	defer func() {
		if err := userConn.Close(); err != nil {
			slog.Error("close grpc connection", "error", err)
		}
	}()

	mux, err := newMux(ctx, authConn, userConn)
	if err != nil {
		return err
	}

	// Каждый следующий оборачивает предыдущие, поэтому запрос проходит список снизу вверх
	var handler http.Handler = mux
	for _, wrap := range []func(http.Handler) http.Handler{
		middleware.Auth(client.NewAuthClient(authConn)),
		middleware.Metrics,
		middleware.Logging,
		middleware.RequestID,
	} {
		handler = wrap(handler)
	}

	return serve(ctx, cfg, handler)
}

func newMux(ctx context.Context, authConn, userConn *grpc.ClientConn) (*runtime.ServeMux, error) {
	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(middleware.BlockIncomingHeaders),
		runtime.WithMetadata(middleware.UserIDMetadata),
		runtime.WithMiddlewares(middleware.RecordRoute),
	)

	if err := authpb.RegisterAuthServiceHandler(ctx, mux, authConn); err != nil {
		return nil, fmt.Errorf("register auth gateway: %w", err)
	}
	if err := userv1.RegisterUserServiceHandler(ctx, mux, userConn); err != nil {
		return nil, fmt.Errorf("register user gateway: %w", err)
	}

	uploadAvatar := upload.Avatar(mux, userv1.NewUserServiceClient(userConn))
	if err := mux.HandlePath(http.MethodPost, "/api/v1/users/{user_id}/avatar", uploadAvatar); err != nil {
		return nil, fmt.Errorf("register avatar upload: %w", err)
	}

	healthz := func(w http.ResponseWriter, _ *http.Request, _ map[string]string) { _, _ = w.Write([]byte("ok")) }
	if err := mux.HandlePath(http.MethodGet, "/healthz", healthz); err != nil {
		return nil, fmt.Errorf("register healthz: %w", err)
	}

	return mux, nil
}

func serve(ctx context.Context, cfg *config.AppConfig, handler http.Handler) error {
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	opsServer := ops.NewServer(cfg.MetricsAddr)
	defer func() {
		if err := opsServer.Close(); err != nil {
			slog.Error("close ops server", "error", err)
		}
	}()

	errCh := make(chan error, 2)
	go func() { errCh <- fmt.Errorf("http server: %w", server.ListenAndServe()) }()
	go func() { errCh <- fmt.Errorf("ops server: %w", opsServer.ListenAndServe()) }()
	log.Printf("HTTP gateway started on %s", cfg.HTTPAddr)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http shutdown: %w", err)
	}
	return nil
}
