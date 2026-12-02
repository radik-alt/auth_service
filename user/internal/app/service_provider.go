package app

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/radik-alt/auth_service/user/internal/config"
	"github.com/radik-alt/auth_service/user/internal/handler"
	"github.com/radik-alt/auth_service/user/internal/repository"
	"github.com/radik-alt/auth_service/user/internal/repository/postgres"
	imageclient "github.com/radik-alt/auth_service/user/internal/repository/s3"
	"github.com/radik-alt/auth_service/user/internal/service"
	"github.com/radik-alt/auth_service/user/internal/service/user"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

type serviceProvider struct {
	cfg *config.AppConfig

	pgPool        *pgxpool.Pool
	userRepo      repository.UserRepository
	userService   service.UserService
	avatarService service.AvatarUserService
	userHandler   userv1.UserServiceServer
	s3Client      *s3.Client
	avatarStorage *imageclient.AvatarStorage
}

func newServiceProvider(cfg *config.AppConfig) *serviceProvider {
	return &serviceProvider{cfg: cfg}
}

func (p *serviceProvider) PGPool(ctx context.Context) (*pgxpool.Pool, error) {
	if p.pgPool == nil {
		pool, err := postgres.NewPool(ctx, p.cfg.DB)
		if err != nil {
			return nil, err
		}
		p.pgPool = pool
	}
	return p.pgPool, nil
}

func (p *serviceProvider) S3Client(ctx context.Context) (*s3.Client, error) {
	if p.s3Client == nil {
		client, err := imageclient.NewS3Client(
			ctx,
			p.cfg.S3Conf.Endpoint,
			p.cfg.S3Conf.AccessKey,
			p.cfg.S3Conf.SecretKey,
		)

		if err != nil {
			return nil, err
		}
		p.s3Client = client
	}

	return p.s3Client, nil
}

func (p *serviceProvider) UserRepo(ctx context.Context) (repository.UserRepository, error) {
	if p.userRepo == nil {
		pool, err := p.PGPool(ctx)
		if err != nil {
			return nil, err
		}
		p.userRepo = postgres.NewUserRepo(pool)
	}
	return p.userRepo, nil
}

func (p *serviceProvider) UserService(ctx context.Context) (service.UserService, error) {
	if p.userService == nil {
		userRepo, err := p.UserRepo(ctx)
		if err != nil {
			return nil, err
		}

		avatarService, err := p.AvatarService(ctx)
		if err != nil {
			return nil, err
		}
		p.userService = user.NewUserService(userRepo, avatarService)
	}
	return p.userService, nil
}

func (p *serviceProvider) AvatarService(ctx context.Context) (service.AvatarUserService, error) {
	if p.avatarService == nil {
		storage, err := p.AvatarStorage(ctx)
		if err != nil {
			return nil, err
		}
		userRepo, err := p.UserRepo(ctx)
		if err != nil {
			return nil, err
		}
		p.avatarService = user.NewAvatarUserService(storage, userRepo)
	}
	return p.avatarService, nil
}

func (p *serviceProvider) AvatarStorage(ctx context.Context) (*imageclient.AvatarStorage, error) {
	if p.avatarStorage == nil {
		internal, err := imageclient.NewS3Client(ctx, p.cfg.S3Conf.Endpoint, p.cfg.S3Conf.AccessKey, p.cfg.S3Conf.SecretKey)
		if err != nil {
			return nil, err
		}
		public, err := imageclient.NewS3Client(ctx, p.cfg.S3Conf.PublicEndpoint, p.cfg.S3Conf.AccessKey, p.cfg.S3Conf.SecretKey)
		if err != nil {
			return nil, err
		}
		p.avatarStorage = imageclient.NewAvatarStorage(internal, public, p.cfg.S3Conf.Bucket)
	}
	return p.avatarStorage, nil
}

func (p *serviceProvider) UserHandler(ctx context.Context) (userv1.UserServiceServer, error) {
	if p.userHandler == nil {
		userService, err := p.UserService(ctx)
		if err != nil {
			return nil, err
		}

		avatarService, err := p.AvatarService(ctx)
		if err != nil {
			return nil, err
		}

		p.userHandler = handler.NewUserHandler(userService, avatarService)
	}
	return p.userHandler, nil
}

func (p *serviceProvider) Close() error {
	if p.pgPool != nil {
		p.pgPool.Close()
	}
	return nil
}
