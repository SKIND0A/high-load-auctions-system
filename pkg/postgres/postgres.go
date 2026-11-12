package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, connString string,) (*pgxpool.Pool, error){
	conn, err := pgxpool.ParseConfig(connString)
	if err != nil{
		return nil, err
	}

	
}