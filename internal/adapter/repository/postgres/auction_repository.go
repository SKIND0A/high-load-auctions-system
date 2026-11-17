package postgres

import (
	"context"
	"fmt"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuctionRepository struct {
	db *pgxpool.Pool
}

func NewAuctionRepository(db *pgxpool.Pool) *AuctionRepository {
	return &AuctionRepository{db: db}
}

func (r *AuctionRepository) Create(ctx context.Context, auction *entity.Auction) error {
	query := `INSERT INTO auctions(id, account_id, title, description, 
			  type, status, start_price, current_price, 
			  min_step, reserve_price, start_at, end_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
			  $9, $10, $11, $12)`

	_, err := r.db.Exec(
		ctx, 
		query,
		auction.ID, 
		auction.AccountID, 
		auction.Title,
		auction.Description, 
		auction.Type, 
		auction.Status, 
		auction.StartPrice,
		auction.CurrentPrice, 
		auction.MinStep, 
		auction.ReservePrice, 
		auction.StartAt,
		auction.EndAt,
	)
	if err != nil {
		return fmt.Errorf("create auction: %w", err)
	}
	return nil
}

func (r *AuctionRepository) GetByID(ctx context.Context, id string) (*entity.Auction, error) {
	query := `SELECT id, account_id, winner_id, title, description, 
			  type, status, start_price, current_price, 
			  min_step, reserve_price, start_at, end_at, created_at, update_at
			  FROM auctions 
			  WHERE id = $1`
	
	var auc entity.Auction

	err := r.db.QueryRow(ctx, query, id).Scan(
		&auc.ID,
		&auc.AccountID,
		&auc.WinnerID,
		&auc.Title,
		&auc.Description,
		&auc.Type,
		&auc.Status,
		&auc.StartPrice,
		&auc.CurrentPrice,
		&auc.MinStep,
		&auc.ReservePrice,
		&auc.StartAt,
		&auc.EndAt,
		&auc.CreatedAt,
		&auc.UpdatedAt,
	)
	if err != nil{
		return nil, fmt.Errorf("query user: %w", err)
	}

	return &auc, nil
}

