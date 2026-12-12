package adapter

import "context"

type ctxKey string

const accountIDKey ctxKey = "userID"

func WithAccountID(ctx context.Context, accountID string) context.Context{
	return context.WithValue(ctx, accountIDKey, accountID)
}

func AccountIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(accountIDKey).(string)
	if !ok {
		return "", false
	}

	return id, true
}