package adapter

import (
	"context"
	"errors"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/SKIND0A/high-load-auctions-system/pkg/logger"
	auctionv1 "github.com/SKIND0A/high-load-auctions-system/pkg/pb/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthUseCase interface {
	Register(ctx context.Context, email, password string) (accessToken string, accountID string, err error)
	Login(ctx context.Context, email, password string) (accessToken string, accountID string, err error)
}

type AuthServer struct {
	auctionv1.UnimplementedAuthServiceServer
	authUC AuthUseCase
	log    logger.Logger
}

func NewAuthServer(authUC AuthUseCase, log logger.Logger) *AuthServer {
	return &AuthServer{
		authUC: authUC,
		log:    log,
	}
}

func (s *AuthServer) Register(ctx context.Context, req *auctionv1.RegisterRequest) (*auctionv1.AuthResponse, error) {
	token, accountID, err := s.authUC.Register(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrEmailAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, err.Error())
		case errors.Is(err, entity.ErrEmailEmpty), errors.Is(err, entity.ErrEmailStringLow):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			s.log.Error(ctx, "register failed", err, map[string]any{
				"email": req.GetEmail(),
			})
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}

	return &auctionv1.AuthResponse{
		AccessToken: token,
		AccountId:   accountID,
	}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *auctionv1.LoginRequest) (*auctionv1.AuthResponse, error) {
	token, accountID, err := s.authUC.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		if errors.Is(err, entity.ErrInvalidCredentials) {
			return nil, status.Error(codes.Unauthenticated, "invalid email or password")
		}

		s.log.Error(ctx, "login failed", err, map[string]any{
			"email": req.GetEmail(),
		})
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &auctionv1.AuthResponse{
		AccessToken: token,
		AccountId:   accountID,
	}, nil
}
