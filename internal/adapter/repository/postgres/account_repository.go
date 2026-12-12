package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/SKIND0A/high-load-auctions-system/internal/domain/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(ctx context.Context, account *entity.Account) error {
	query := `INSERT INTO accounts(id, email, password_hash) VALUES($1, $2, $3)`

	_, err := r.db.Exec(ctx, query, account.ID, account.Email, account.PasswordHash)

	var pgErr *pgconn.PgError

	if err != nil {
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return fmt.Errorf("create account: %w", err)
			}
		}
	}
	return nil
}

func (r *AccountRepository) GetByID(ctx context.Context, id string) (*entity.Account, error) {
	query := `SELECT id, email, balance, locked_balance, created_at, updated_at, password_hash
			  FROM accounts
			  WHERE id = $1`

	var acc entity.Account

	err := r.db.QueryRow(ctx, query, id).Scan(
		&acc.ID,
		&acc.Email,
		&acc.Balance,
		&acc.LockedBalance,
		&acc.CreatedAt,
		&acc.UpdateAt,
		&acc.PasswordHash,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrAccountNotFound
		}
	}
	return &acc, nil
}

func (r *AccountRepository) GetByEmail(ctx context.Context, email string) (*entity.Account, error) {
	query := `SELECT id, email, balance, locked_balance, created_at, updated_at, password_hash
			  FROM accounts
			  WHERE email = $1`

	var acc entity.Account

	err := r.db.QueryRow(ctx, query, email).Scan(
		&acc.ID,
		&acc.Email,
		&acc.Balance,
		&acc.LockedBalance,
		&acc.CreatedAt,
		&acc.UpdateAt,
		&acc.PasswordHash,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entity.ErrAccountNotFound
		}
		return nil, fmt.Errorf("get account by email: %w", err)
	}

	return &acc, nil
}
