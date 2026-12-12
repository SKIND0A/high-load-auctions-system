package adapter

import (
	"context"
	"errors"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/internal/usecase/auction"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
	auctionv1 "github.com/SKIND0A/high-load-auctions-system/pkg/pb/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuctionServer struct {
	auctionv1.UnimplementedAuctionServiceServer
	service *auction.Service
	log     logger.Logger
}

func NewAuctionServer(servise *auction.Service, log logger.Logger) *AuctionServer {
	return &AuctionServer{UnimplementedAuctionServiceServer: auctionv1.UnimplementedAuctionServiceServer{}, service: servise, log: log}
}

func toProtoAuction(auc *entity.Auction) *auctionv1.Auction {
	if auc == nil {
		return nil
	}

	var winnerID string
	if auc.WinnerID != nil {
		winnerID = *auc.WinnerID
	}

	return &auctionv1.Auction{
		Id:           auc.ID,
		AccountId:    auc.AccountID,
		WinnerId:     winnerID,
		Title:        auc.Title,
		Description:  auc.Description,
		Type:         string(auc.Type),
		Status:       string(auc.Status),
		StartPrice:   auc.StartPrice,
		CurrentPrice: auc.CurrentPrice,
		MinStep:      auc.MinStep,
		ReservePrice: auc.ReservePrice,
		StartAt:      timestamppb.New(auc.StartAt),
		EndAt:        timestamppb.New(auc.EndAt),
		CreatedAt:    timestamppb.New(auc.CreatedAt),
		UpdatedAt:    timestamppb.New(auc.UpdatedAt),
	}
}

func (s *AuctionServer) CreateAuction(ctx context.Context, req *auctionv1.CreateAuctionRequest) (*auctionv1.CreateAuctionResponse, error) {
	accountID, ok := AccountIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "account id not found in context")
	}

	input := auction.CreateAuctionInput{
		AccountID:    accountID,
		Title:        req.GetTitle(),
		Description:  req.GetDescription(),
		Type:         entity.AuctionType(req.GetType()),
		StartPrice:   req.GetStartPrice(),
		CurrentPrice: 0,
		MinStep:      req.GetMinStep(),
		ReservePrice: req.GetReservePrice(),
		StartAt:      req.GetStartAt().AsTime(),
		EndAt:        req.GetEndAt().AsTime(),
		Settings:     req.GetSettings(),
	}

	auc, err := s.service.CreateAuction(ctx, input)
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrAccountNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, entity.ErrUnsupportedAuctionType):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			s.log.Error(ctx, "create auction failed", err, map[string]any{
				"account_id": accountID,
			})
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}
	return &auctionv1.CreateAuctionResponse{Auction: toProtoAuction(auc)}, nil
}

func (s *AuctionServer) GetAuction(ctx context.Context, req *auctionv1.GetAuctionRequest) (*auctionv1.GetAuctionResponse, error) {
	auc, err := s.service.GetAuction(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, entity.ErrAuctionNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		s.log.Error(ctx, "get auction failed", err)
		return nil, status.Error(codes.Internal, "internal server error")
	}
	return &auctionv1.GetAuctionResponse{Auction: toProtoAuction(auc)}, nil
}

func (s *AuctionServer) PlaceBid(ctx context.Context, req *auctionv1.PlaceBidRequest) (*auctionv1.PlaceBidResponse, error) {
	accountID, ok := AccountIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "account id not found in context")
	}
	err := s.service.PlaceBid(ctx, req.GetAuctionId(), accountID, req.GetAmount())
	if err != nil {
		if errors.Is(err, entity.ErrMinStepSmall) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		s.log.Error(ctx, "place bid failed", err)
		return nil, status.Error(codes.Internal, "internal server error")
	}
	return &auctionv1.PlaceBidResponse{}, nil
}
