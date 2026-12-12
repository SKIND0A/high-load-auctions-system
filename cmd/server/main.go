package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	grpcAdapter "github.com/SKIND0A/high-load-auctions-system/internal/adapter/grpc"
	"github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/broker/rabbit"
	postgresRepo "github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/postgres"
	redisRepo "github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/redis"
	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase/auction"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase/auction/strategies"
	"github.com/SKIND0A/high-load-auctions-system/pkg/auth"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
	auctionv1 "github.com/SKIND0A/high-load-auctions-system/pkg/pb/auction/v1"
	"github.com/SKIND0A/high-load-auctions-system/pkg/postgres"
	"github.com/SKIND0A/high-load-auctions-system/pkg/redis"
	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log := logger.New(nil)

	// PostgreSQL
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatal(ctx, "failed to connect to postgres", err)
	}
	defer pool.Close()

	// Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	redisPass := os.Getenv("REDIS_PASSWORD")

	redisClient, err := redis.NewClient(ctx, redisAddr, redisPass, 0)
	if err != nil {
		log.Fatal(ctx, "failed to connect to redis", err)
	}
	defer redisClient.Close()

	// RabbitMQ
	rabbitURL := os.Getenv("RABBITMQ_URL")
	rabbitPublisher, err := rabbit.NewBidPublisher(rabbitURL, "bids_queue")
	if err != nil {
		log.Fatal(ctx, "failed to connect to rabbitmq", err)
	}
	defer rabbitPublisher.Close()

	// JWT и безопасность
	secret := os.Getenv("JWT_KEY")
	if secret == "" {
		log.Fatal(ctx, "JWT_SECRET is not set", nil)
	}
	tokenManager := auth.NewTokenManager(secret)

	// Репозитории, стратегии и UseCase
	aucRepo := postgresRepo.NewAuctionRepository(pool)
	accRepo := postgresRepo.NewAccountRepository(pool)
	bidCache := redisRepo.NewBidRepository(redisClient)

	strategyMap := map[entity.AuctionType]usecase.AucStrategy{
		entity.AuctionTypeEnglish: strategies.NewEnglishStrategy(),
	}

	auctionService := auction.NewService(aucRepo, accRepo, bidCache, rabbitPublisher, tokenManager, strategyMap, log)
	//authService := adapter.NewAuctionServer(auctionService, log)

	// gRPC-сервер и хендлеры
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatal(ctx, "failed to listen tcp", err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpcAdapter.AuthInterceptor(tokenManager)),
	)

	auctionServer := grpcAdapter.NewAuctionServer(auctionService, log)
	authServer := grpcAdapter.NewAuthServer(auctionService, log)

	auctionv1.RegisterAuctionServiceServer(grpcServer, auctionServer)
	auctionv1.RegisterAuthServiceServer(grpcServer, authServer)

	go func() {
		log.Info(ctx, "gRPC server started", map[string]any{"port": grpcPort})
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal(ctx, "gRPC server failed", err)
		}
	}()

	// Остановка
	<-ctx.Done()
	log.Info(ctx, "shutting down gRPC server gracefully...")
	grpcServer.GracefulStop()
	log.Info(ctx, "server stopped")
}
