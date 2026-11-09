package strategies

import (
	"testing"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
)

func TestValidateSettings(t *testing.T) {
	test := []struct {
		name    string
		step    []byte
		wantErr bool
	}{
		{name:    "valid json with positive min step",step:    []byte(`{"min_step": 1000}`),wantErr: false}, 
		{name:    "invalid min step zero",step:    []byte(`{"min_step": 0}`),wantErr: true}, 
		{name:    "negative min step",step:    []byte(`{"min_step": -1}`),wantErr: true}, 
		{name:    "malformed json syntax",step:    []byte(`{"min_step": `),wantErr: true}, 
		{name:    "empty json object",step:    []byte(`{}`),wantErr: true},
	}

	for _, value := range test {
		t.Run(value.name, func(t *testing.T) {
			strategy := NewEnglishStrategy()
			err := strategy.ValidateSettings(value.step)
			if (err != nil) != value.wantErr {
				t.Fatalf("expected error: %v, got: %v", value.wantErr, err)
			}
		})
	}
}

func TestEnglishStrategy_ValidateBid(t *testing.T) {
	strategy := NewEnglishStrategy()

	existingWinnerID := "user-alice-111"
	bidderID := "user-bob-222"

	tests := []struct {
		name          string
		auction       *entity.Auction
		bid           *entity.Bid
		wantErr       bool
		expectedPrice int64
	}{
		{
			name: "first bid equals start price - success",
			auction: &entity.Auction{
				StartPrice:   10000, 
				CurrentPrice: 0,
				MinStep:      500, 
				WinnerID:     nil, 
			},
			bid: &entity.Bid{
				AccountID: bidderID,
				Amount:    10000,
			},
			wantErr:       false,
			expectedPrice: 10000,
		},
		{
			name: "first bid below start price - error",
			auction: &entity.Auction{
				StartPrice:   10000,
				CurrentPrice: 0,
				MinStep:      500,
				WinnerID:     nil,
			},
			bid: &entity.Bid{
				AccountID: bidderID,
				Amount:    9900,
			},
			wantErr: true,
		},
		{
			name: "next bid exactly with min step - success",
			auction: &entity.Auction{
				StartPrice:   10000,
				CurrentPrice: 10000,
				MinStep:      500,
				WinnerID:     &existingWinnerID,
			},
			bid: &entity.Bid{
				AccountID: bidderID,
				Amount:    10500, 
			},
			wantErr:       false,
			expectedPrice: 10500,
		},
		{
			name: "next bid higher than min step (aggressive) - success",
			auction: &entity.Auction{
				StartPrice:   10000,
				CurrentPrice: 10000,
				MinStep:      500,
				WinnerID:     &existingWinnerID,
			},
			bid: &entity.Bid{
				AccountID: bidderID,
				Amount:    15000, 
			},
			wantErr:       false,
			expectedPrice: 15000,
		},
		{
			name: "next bid lower than min step - error",
			auction: &entity.Auction{
				StartPrice:   10000,
				CurrentPrice: 10000,
				MinStep:      500,
				WinnerID:     &existingWinnerID,
			},
			bid: &entity.Bid{
				AccountID: bidderID,
				Amount:    10400, 
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update, err := strategy.ValidateBid(tt.auction, tt.bid)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if update == nil {
				t.Fatal("expected non-nil AuctionStateUpdate")
			}

			if update.NewCurrentPrice != tt.expectedPrice {
				t.Errorf("expected new price %d, got %d", tt.expectedPrice, update.NewCurrentPrice)
			}

			if update.NewWinnerID == nil || *update.NewWinnerID != tt.bid.AccountID {
				t.Errorf("expected winner %s, got %v", tt.bid.AccountID, update.NewWinnerID)
			}

			if update.AuctionFinished {
				t.Errorf("expected auction not to be finished, got true")
			}
		})
	}
}
