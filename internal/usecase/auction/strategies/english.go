package strategies

import (
	"encoding/json"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
)

type englishSettings struct {
	Minstep int64 `json:"min_step"`
}

type EnglishStrategy struct{}

func NewEnglishStrategy() *EnglishStrategy {
	return &EnglishStrategy{}
}

func (s *EnglishStrategy) ValidateSettings(rawSettings []byte) error {
	var eng_setting englishSettings
	err := json.Unmarshal(rawSettings, &eng_setting)
	if err != nil {
		return err
	}
	if eng_setting.Minstep <= 0 {
		return entity.ErrMinStepSmall
	}
	return nil
}

func (s *EnglishStrategy) ValidateBid(auction *entity.Auction, bid *entity.Bid) (*entity.AucStateUpdate, error) {
	var minRequired int64
	if auction.WinnerID == nil {
		minRequired = auction.StartPrice
	} else {
		minRequired = auction.CurrentPrice + auction.MinStep
	}
	if bid.Amount < minRequired {
		return nil, entity.ErrBidLow
	}
	return &entity.AucStateUpdate{NewCurrentPrice: bid.Amount, NewWinnerID: &bid.AccountID, AuctionFinished: false}, nil
}
