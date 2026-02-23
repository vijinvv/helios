package postgres

import (
	"database/sql"
	"fmt"
	"helios/internal/platform/config"

	_ "github.com/lib/pq"
)

func Connect(
	pgConfig *config.PostgresConfig,
) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		pgConfig.Host,
		pgConfig.Port,
		pgConfig.User,
		pgConfig.Password,
		pgConfig.DBName,
		pgConfig.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	return db, db.Ping()
}

func Close(db *sql.DB) error {
	return db.Close()
}
