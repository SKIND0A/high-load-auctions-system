package usecase

import (
	"context"
	"time"

	"github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/broker/rabbit"
	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
)

type AccountRepository interface {
	Create(ctx context.Context, account *entity.Account) error
	GetByID(ctx context.Context, id string) (*entity.Account, error)
	GetByEmail(ctx context.Context, email string) (*entity.Account, error)
}

type AuctionRepository interface {
	Create(ctx context.Context, auction *entity.Auction) error //create auctions
	//CreateBatch(ctx context.Context, auctions []*entity.Auction) error
	GetByID(ctx context.Context, id string) (*entity.Auction, error)
	//UpdateState(ctx context.Context, id string, update *entity.AucStateUpdate) error
}

type AucStrategy interface {
	ValidateSettings(rawSettings []byte) error                                            // Checking config auc when creating
	ValidateBid(auction *entity.Auction, bid *entity.Bid) (*entity.AucStateUpdate, error) // Checking bid during trading
}

type BidCacheRepositry interface {
	SaveAuctionState(ctx context.Context, auc *entity.Auction) error
	PlaceBid(ctx context.Context, auctionID, bidderID string, amount int64, now time.Time) error
}

type BidEventPublish interface {
	PublishBidPlaced(ctx context.Context, event rabbit.BidPlacedEvent) error
}

type TokenManager interface {
	GenerateToken(AccountID string) (string, error)
	ParseToken(tokenStr string) (string, error)
}

type AuthUseCase interface{
	Register(ctx context.Context, email, password string) (string, string, error)
	Login(ctx context.Context, email, password string) (string, string, error)
}