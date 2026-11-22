package grpc

import (
	"context"
	"errors"
	"fmt"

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
	input := auction.CreateAuctionInput{
		AccountID:    req.GetAccountId(),
		Title:        req.GetTitle(),
		Description:  req.GetDescription(),
		Type: entity.AuctionType(req.GetType()),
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
		if errors.Is(err, entity.ErrAuctionNotFound) {
			s.log.Error(ctx, "create auction failed", err)
			return nil, fmt.Errorf("invalid create auction: %w", err)
		}
		s.log.Error(ctx, "get aution failed", err)
		return nil, status.Error(codes.Internal, "internal server error")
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

func (s *AuctionServer) PlaceBid(ctx context.Context, req *auctionv1.PlaceBidRequest) (*auctionv1.PlaceBidResponse, error){
	err := s.service.PlaceBid(ctx, req.GetAuctionId(), req.GetAccountId(), req.GetAmount()); if err != nil{
		if errors.Is(err, entity.ErrMinStepSmall){
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		s.log.Error(ctx, "place bid failed", err)
		return nil, status.Error(codes.Internal, "internal server error")
	}
	return &auctionv1.PlaceBidResponse{}, nil
}