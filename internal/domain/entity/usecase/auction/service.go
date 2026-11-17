package auction

import (
	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity/usecase"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
)

type Service struct {
	aucRepo    usecase.AuctionRepository
	accRepo    usecase.AccountRepository
	strategies map[entity.AuctionType]usecase.AucStrategy
	log    logger.Logger
}

func NewService(aucRepo usecase.AuctionRepository, accRepo usecase.AccountRepository, strategies map[entity.AuctionType]usecase.AucStrategy, log logger.Logger) *Service {
	return &Service{aucRepo: aucRepo, accRepo: accRepo, strategies: strategies, log: log}
}

func (s *Service) Create(){}