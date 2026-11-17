package main

import (
	"context"
	"fmt"
	"os"

	postgresRepo "github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/postgres"
	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase/auction"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase/auction/strategies"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
	"github.com/SKIND0A/high-load-auctions-system/pkg/postgres"
)

func main() {
	ctx := context.Background()
	log := logger.New(nil)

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

	aucRepo := postgresRepo.NewAuctionRepository(pool)
	accRepo := postgresRepo.NewAccountRepository(pool)

	strategyMap := map[entity.AuctionType]usecase.AucStrategy{
		entity.AuctionTypeEnglish: strategies.NewEnglishStrategy(),
	}

	auctionService := auction.NewService(aucRepo, accRepo, strategyMap, log)
	_ = auctionService

	log.Info(ctx, "auction service initialized successfully")
}
