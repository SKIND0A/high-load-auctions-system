package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const(
	
)
func NewPool(ctx context.Context, connString string,) (*pgxpool.Pool, error){
	conn, err := pgxpool.ParseConfig(connString)
	if err != nil{
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	conn.MaxConns = 25
	conn.MinConns = 5
	if conn.MinConns > conn.MaxConns{
		return nil, fmt.Errorf("min connects > max connects : %w", err)
	}
	conn.MaxConnLifetime = 30 *time.Minute
	conn.MaxConnIdleTime = 15 *time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, conn)
	if err != nil{
		return nil, fmt.Errorf("dont create pool: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil{
		return nil,  fmt.Errorf(" no connection to the database: %w", err)
	}
	return pool, nil
}