package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/redis/go-redis/v9"
)

var (
	ErrAuctionNotCached = errors.New("auction not found in cache")
	ErrAuctionNotActive = errors.New("auction is not active")
	ErrAuctionExpired   = errors.New("auction has already ended")
	ErrBidTooLow        = errors.New("bid amount is too low")
)

type BidRepository struct {
	client *redis.Client
}

func NewBidRepository(client *redis.Client) *BidRepository {
	return &BidRepository{client: client}
}

func (r *BidRepository) SaveAuctionState(ctx context.Context, auc *entity.Auction) error {
	key := fmt.Sprintf("auction: %s", auc.ID)

	winnerID := ""
	if auc.WinnerID != nil {
		winnerID = *auc.WinnerID
	}

	err := r.client.HSet(ctx, key, map[string]any{
		"current_price": auc.CurrentPrice,
		"min_step":      auc.MinStep,
		"start_price":   auc.StartPrice,
		"winner_id":     winnerID,
		"status":        string(auc.Status),
		"end_at":        auc.EndAt.Unix(),
	}).Err()
	if err != nil {
		return fmt.Errorf("redis hset auction state: %w", err)
	}

	ttl := time.Until(auc.EndAt) + 12*time.Hour
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	if err := r.client.Expire(ctx, key, ttl).Err(); err != nil {
		return fmt.Errorf("redis expire auction state: %w", err)
	}
	return nil
}

var BidScript = redis.NewScript(`
	if redis.call('EXISTS', KEYS[1]) == 0 then
		return -1
	end

	local vals = redis.call('HMGET', KEYS[1], 'status', 'end_at', 'current_price', 'min_step', 'start_price', 'winner_id')
	local status = vals[1]
	local end_at = tonumber(vals[2])
	local current_price = tonumber(vals[3])
	local min_step = tonumber(vals[4])
	local start_price = tonumber(vals[5])
	local winner_id = vals[6]

	if status ~= 'active' then
		return -2
	end

	local now = tonumber(ARGV[3])
	if now >= end_at then
		return -3
	end

	local bid_amount = tonumber(ARGV[1])
	local min_required = start_price
	if winner_id ~= nil and winner_id ~= '' then
		min_required = current_price + min_step
	end

	if bid_amount < min_required then
		return -4
	end

	redis.call('HSET', KEYS[1], 'current_price', ARGV[1], 'winner_id', ARGV[2])
	return 1
`)

func (r *BidRepository) PlaceBid(ctx context.Context, auctionID, bidderID string, amount int64, now time.Time) error {
	key := fmt.Sprintf("auction:%s", auctionID)

	res, err := BidScript.Run(ctx, r.client, []string{key}, amount, bidderID, now.Unix()).Int()
	if err != nil {
		return fmt.Errorf("redis place bid script: %w", err)
	}

	switch res {
	case 1:
		return nil
	case -1:
		return ErrAuctionNotCached
	case -2:
		return ErrAuctionNotActive
	case -3:
		return ErrAuctionExpired
	case -4:
		return ErrBidTooLow
	default:
		return fmt.Errorf("unexpected script result: %d", res)
	}
}
