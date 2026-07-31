package engine

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// SaveTick merekam data harga tick ke PostgreSQL secara asinkron
func (r *Repository) SaveTick(ctx context.Context, symbol string, bid, ask float64) error {
	query := `INSERT INTO market_ticks (symbol, bid, ask) VALUES ($1, $2, $3)`
	_, err := r.db.Exec(ctx, query, symbol, bid, ask)
	if err != nil {
		return fmt.Errorf("gagal menyimpan tick: %w", err)
	}
	return nil
}