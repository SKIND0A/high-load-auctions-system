package strategies

import "errors"

var (
	ErrBidLow                 = errors.New("bid amount is too low")
	ErrUnsupportedAuctionType = errors.New("unsupported auction type")
)
