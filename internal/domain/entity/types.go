package entity

// TYPE AUCTION 

type AuctionType string

const (
	AuctionTypeEnglish   AuctionType = "english" //Eng auc
	AuctionTypeDutch     AuctionType = "dutch" // holland auc
	AuctionTypeSealedBid AuctionType = "sealed_bid" // blind auc
)

// STATUS AUCTION

type AuctionStatus string

const (
	AuctionStatusDraft    AuctionStatus = "draft" 
	AuctionStatusActive   AuctionStatus = "active"
	AuctionStatusFinished AuctionStatus = "finished"
	AuctionStatusCanceled AuctionStatus = "canceled"
)

// CONSTAN FOR STATUS BID

type BidStatus string

const(
	BidStatusPending BidStatus = "pending"
	BidStatusAccepted BidStatus = "accepted"
	BidStatusRejected BidStatus = "rejected"
	BidStatusOutbid BidStatus = "outbid"
)