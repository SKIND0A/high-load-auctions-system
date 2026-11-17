package usecase

import (
	"context"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/google/uuid"
)

type AccountRepository interface {
	Create(ctx context.Context, account *entity.Account) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Account, error)
}

type AuctionRepository interface {
	Create(ctx context.Context, auction *entity.Auction) error //create auctions
	//CreateBatch(ctx context.Context, auctions []*entity.Auction) error
	GetByID(ctx context.Context, id string) (*entity.Auction, error)
	UpdateState(ctx context.Context, id uuid.UUID, update *entity.AucStateUpdate) error
}

type AucStrategy interface {
	ValidateSettings(rawSettings []byte) error                       // Checking config auc when creating
	ValidateBid(auction *entity.Account, bid *entity.Bid) (*entity.AucStateUpdate, error) // Checking bid during trading
}
