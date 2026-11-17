package auction

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
	"github.com/google/uuid"
)

type Service struct {
	aucRepo    usecase.AuctionRepository
	accRepo    usecase.AccountRepository
	strategies map[entity.AuctionType]usecase.AucStrategy
	log        logger.Logger
}

func NewService(aucRepo usecase.AuctionRepository, accRepo usecase.AccountRepository, strategies map[entity.AuctionType]usecase.AucStrategy, log logger.Logger) *Service {
	return &Service{aucRepo: aucRepo, accRepo: accRepo, strategies: strategies, log: log}
}

func (s *Service) CreateAuction(ctx context.Context, input CreateAuctionInput) (*entity.Auction, error) {

	_, err := s.accRepo.GetByID(ctx, input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("couldn't find user: %w", err)
	}
	strategy, ok := s.strategies[input.Type]
	if !ok {
		return nil, errors.New("unsupported auction type")
	}

	err = strategy.ValidateSettings(input.Settings)
	if err != nil{
		return nil, errors.New("auction settings novalid")
	}
	
	now := time.Now().UTC()
	auc := &entity.Auction{
		ID:           uuid.New().String(),
		AccountID:    input.AccountID,
		Title:        input.Title,
		Description:  input.Description,
		Type:         input.Type,
		Status:       entity.AuctionStatusActive,
		StartPrice:   input.StartPrice,
		CurrentPrice: input.CurrentPrice,
		MinStep:      input.MinStep,
		ReservePrice: input.ReservePrice,
		WinnerID:     nil,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	
	err = s.aucRepo.Create(ctx, auc)
	if err !=nil{
		return nil, fmt.Errorf("create auction: %w", err)
	}

	s.log.Info(ctx, "auction created", map[string]any{
		"auction_id": auc.ID,
		"account_id": auc.AccountID,
	})

 return auc, nil
}


func (s *Service) GetAuction(ctx context.Context, id string)(*entity.Auction, error){
	auc, err := s.aucRepo.GetByID(ctx, id)
	if err != nil{
		return nil, fmt.Errorf("couldn't find auction: %w", err)
	}
	return auc, nil
}