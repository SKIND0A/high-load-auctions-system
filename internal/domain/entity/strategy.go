package entity



type AucStateUpdate struct{
	NewCurrentPrice int64
	NewWinnerID *string
	AuctionFinished bool
}

type AucStrategy interface {
	ValidateSettings(rawSettings []byte) error // Checking config auc when creating
	ValidateBid(auction *Auction, bid *Bid) (*AucStateUpdate, error) // Checking bid during trading
}
