package adapter

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type tokenParser interface {
	ParseToken(tokenStr string) (string, error)
}

func AuthInterceptor(p tokenParser) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if strings.HasSuffix(info.FullMethod, "/Register") || strings.HasSuffix(info.FullMethod, "/Login") {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		val := md.Get("authorization")
		if len(val) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization token")
		}

		token, found := strings.CutPrefix(val[0], "Bearer ")
		if !found {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization format")
		}

		token = strings.TrimSpace(token)
		if token == "" {
			return nil, status.Error(codes.Unauthenticated, "empty token")
		}

		accountID, err := p.ParseToken(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
		}

		ctx = WithAccountID(ctx, accountID)

		return handler(ctx, req)
	}
}