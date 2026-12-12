package auction

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/broker/rabbit"
	"github.com/SKIND0A/high-load-auctions-system/internal/adapter/repository/redis"
	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase"
	"github.com/SKIND0A/high-load-auctions-system/pkg/auth"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
	"github.com/google/uuid"
)

type Service struct {
	aucRepo      usecase.AuctionRepository
	accRepo      usecase.AccountRepository
	strategies   map[entity.AuctionType]usecase.AucStrategy
	log          logger.Logger
	bidCache     usecase.BidCacheRepositry
	bidPublisher usecase.BidEventPublish
	tokenManager usecase.TokenManager
}

func NewService(
	aucRepo usecase.AuctionRepository,
	accRepo usecase.AccountRepository,
	bidCache usecase.BidCacheRepositry,
	bidPublisher usecase.BidEventPublish,
	tokenManager usecase.TokenManager,
	strategies map[entity.AuctionType]usecase.AucStrategy,
	log logger.Logger,
) *Service {
	return &Service{
		aucRepo:      aucRepo,
		accRepo:      accRepo,
		bidCache:     bidCache,
		bidPublisher: bidPublisher,
		tokenManager: tokenManager,
		strategies:   strategies,
		log:          log,
	}
}

func (s *Service) CreateAuction(ctx context.Context, input CreateAuctionInput) (*entity.Auction, error) {

	_, err := s.accRepo.GetByID(ctx, input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("couldn't find user: %w", err)
	}
	strategy, ok := s.strategies[input.Type]
	if !ok {
		return nil, fmt.Errorf("%w: %s", entity.ErrUnsupportedAuctionType, input.Type)
	}

	err = strategy.ValidateSettings(input.Settings)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", entity.ErrInvalidAuctionSettings, err)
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
	if err != nil {
		return nil, fmt.Errorf("create auction: %w", err)
	}

	s.log.Info(ctx, "auction created", map[string]any{
		"auction_id": auc.ID,
		"account_id": auc.AccountID,
	})

	err = s.bidCache.SaveAuctionState(ctx, auc)
	if err != nil {
		return nil, fmt.Errorf("cache invalid: %w", err)
	}
	return auc, nil
}

func (s *Service) GetAuction(ctx context.Context, id string) (*entity.Auction, error) {
	auc, err := s.aucRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("couldn't find auction: %w", err)
	}
	return auc, nil
}

func (s *Service) PlaceBid(ctx context.Context, auctionID string, accountID string, amount int64) error {
	now := time.Now()

	err := s.bidCache.PlaceBid(ctx, auctionID, accountID, amount, now)
	if err != nil {
		if errors.Is(err, redis.ErrAuctionNotCached) {
			auc, err := s.aucRepo.GetByID(ctx, auctionID)
			if err != nil {
				return fmt.Errorf("not found aucction id: %w", err)
			}
			err = s.bidCache.SaveAuctionState(ctx, auc)
			if err != nil {
				err = s.bidCache.PlaceBid(ctx, auctionID, accountID, amount, now)
				if err != nil {
					return err
				}
			}
		}
		return err
	}
	event := rabbit.BidPlacedEvent{
		BidID:     uuid.New().String(),
		AuctionID: auctionID,
		AccountID: accountID,
		Amount:    amount,
		CreateAt:  now,
	}
	err = s.bidPublisher.PublishBidPlaced(ctx, event)
	if err != nil {
		return err
	}

	s.log.Info(ctx, "event sending")

	return nil
}

func (s *Service) Register(ctx context.Context, email, password string) (string, string, error) {
	if email == "" {
		return "", "", entity.ErrEmailEmpty
	}
	if len(email) < 6 {
		return "", "", entity.ErrEmailStringLow
	}
	if len(password) < 8 {
		return "", "", fmt.Errorf("password low")
	}

	_, err := s.accRepo.GetByEmail(ctx, email)
	if err != nil {
		if  errors.Is(err, entity.ErrEmailAlreadyExists) {
			return "", "", fmt.Errorf("email already exist: %w", entity.ErrEmailAlreadyExists)
		} else {
			return "", "", fmt.Errorf("account not found: %w", err)
		}
	}

	hash, err := auth.CreateHashPassword(password)
	if err != nil {
		return "", "", fmt.Errorf("create hash: %w", err)
	}

	account := entity.Account{
		ID:           uuid.New().String(),
		Email:        email,
		PasswordHash: string(hash),
		Balance:      0,
	}

	err = s.accRepo.Create(ctx, &account)
	if err != nil {
		return "", "", fmt.Errorf("create account: %w", err)
	}

	token, err := s.tokenManager.GenerateToken(account.ID)
	if err != nil {
		return "", "", fmt.Errorf("genetate token: %w", err)
	}

	s.log.Info(ctx, "user register", map[string]any{"account_id": account.ID})

	return token, account.ID, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (string, string, error) {
	account, err := s.accRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, entity.ErrAccountNotFound) {
			return "", "", entity.ErrInvalidCredentials
		} else {
			return "", "", fmt.Errorf("account not found: %w", err)
		}
	}

	if !auth.CheckPassword(password, account.PasswordHash) {
		return "", "", entity.ErrInvalidCredentials
	}

	token, err := s.tokenManager.GenerateToken(account.ID)
	if err != nil {
		return "", "", fmt.Errorf("genetate token: %w", err)
	}
	s.log.Info(ctx, "user logged in", map[string]any{"account_ID": account.ID})

	return token, account.ID, nil
}
