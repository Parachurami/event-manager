package db

import (
	"context"
	"log"

	"github.com/Parachurami/config"
	"github.com/jackc/pgx/v5"
)

func InitDB(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, config.DB_CONN_STR)
	if err == nil {
		return conn, nil
	}
	log.Fatal(err.Error())
	return nil, err
}
