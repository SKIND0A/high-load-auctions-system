package entity

import "time"

type Auction struct {
	ID                 string
	AccountID          string
	Title, Description string
	Type               AuctionType
	Status             AuctionStatus
	StartPrice         int64
	CurrentPrice       int64
	MinStep            int64
	RecervePrice       int64
	StartAt, EndAt     time.Time
	WinnerID *string
	CreatedAt, UpdatedAt time.Time
}


type Bid struct{
	ID string
	AuctionID string
	AccountID string
	Amount int64
	Status BidStatus
	CreatedAt time.Time
}