package auction

import (
	"time"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
)

type CreateAuctionInput struct {
	AccountID          string
	Title, Description string
	Type               entity.AuctionType
	StartPrice         int64
	CurrentPrice       int64
	MinStep            int64
	ReservePrice       int64
	StartAt            time.Time
	EndAt              time.Time
	Settings           []byte
}
