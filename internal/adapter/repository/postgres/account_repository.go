package postgres

import (
	"context"
	"fmt"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository{
	return &AccountRepository{db:db}
}

func (r *AccountRepository) Create(ctx context.Context, account *entity.Account) error{
	query := `INSERT INTO accounts(id, email) VALUES($1, $2)`

	_, err := r.db.Exec(ctx, query, account.ID,account.Email)
	if err != nil{
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

func (r *AccountRepository)GetByID (ctx context.Context, id string) (*entity.Account, error){
	query := `SELECT id, email, balance, lock_balance, create_at, update_at`

	var acc entity.Account

	err := r.db.QueryRow(ctx, query, id).Scan(
		&acc.ID,
		&acc.Email,
		&acc.Balance,
		&acc.LockedBalance,
		&acc.CreatedAt,
		&acc.UpdateAt,
	)
	if err != nil{
		return nil, fmt.Errorf("query user: %w", err)
	}
	return &acc, nil
}