package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	authpb "github.com/radik-alt/auth_service/auth/pkg/auth/v1"
	"github.com/radik-alt/auth_service/gateway/internal/client"
	"github.com/radik-alt/auth_service/gateway/internal/config"
	"github.com/radik-alt/auth_service/gateway/internal/middleware"
	"github.com/radik-alt/auth_service/gateway/internal/upload"
	"github.com/radik-alt/auth_service/platform/grpcx"
	"github.com/radik-alt/auth_service/platform/logger"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	lg, err := logger.New(os.Stdout, "gateway", cfg.LogLevel)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	slog.SetDefault(lg)

	ctx := context.Background()

	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(middleware.BlockIncomingHeaders),
		runtime.WithMetadata(middleware.UserIDMetadata),
	)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(grpcx.UnaryClientRequestID),
		grpc.WithChainStreamInterceptor(grpcx.StreamClientRequestID),
	}
	if err := authpb.RegisterAuthServiceHandlerFromEndpoint(ctx, mux, cfg.AuthGRPCAddr, opts); err != nil {
		log.Fatalf("register auth gateway: %v", err)
	}
	if err := userv1.RegisterUserServiceHandlerFromEndpoint(ctx, mux, cfg.UserGRPCAddr, opts); err != nil {
		log.Fatalf("register user gateway: %v", err)
	}

	userConn, err := grpc.NewClient(cfg.UserGRPCAddr, opts...)
	if err != nil {
		log.Fatalf("user grpc client: %v", err)
	}
	defer userConn.Close()

	uploadAvatar := upload.Avatar(mux, userv1.NewUserServiceClient(userConn))
	if err := mux.HandlePath(http.MethodPost, "/api/v1/users/{user_id}/avatar", uploadAvatar); err != nil {
		log.Fatalf("register avatar upload: %v", err)
	}

	authConn, err := grpc.NewClient(cfg.AuthGRPCAddr, opts...)
	if err != nil {
		log.Fatalf("auth grpc client: %v", err)
	}
	defer authConn.Close()

	handler := middleware.RequestID(middleware.Logging(middleware.Auth(client.NewAuthClient(authConn))(mux)))

	log.Printf("HTTP gateway started on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, handler); err != nil {
		log.Fatalf("http serve: %v", err)
	}
}
