package database

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {
	var ctx context.Context = context.Background()

	var config *pgxpool.Pool
	var err error
}
