package usecase

import (
	"context"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/google/uuid"
)

type AccountRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Account, error)
}

type AuctionRepository interface{
	Create(ctx context.Context, auction *entity.Auction) error
	CreateBatch(ctx context.Context, auctions []*entity.Auction) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Auction, error)
	UpdateState(ctx context.Context, id uuid.UUID, update *entity.AucStateUpdate) error
}