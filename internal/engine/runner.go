package engine

import (
	"context"
	"fmt"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BotEngine struct {
	repo *Repository
	symbol string
}

func NewBotEngine(dbPool *pgxpool.Pool, symbol string) *BotEngine {
	return &BotEngine{
		repo:   NewRepository(dbPool),
		symbol: symbol,
	}
}

// Start menjalankan loop utama bot secara asinkron
func (b *BotEngine) Start(ctx context.Context) {
	fmt.Printf("Bot Engine mulai memantau simbol: %s\n", b.symbol)
	
	// Simulasi interval pergerakan harga (nantinya diganti dengan stream data live MT5 / WebSocket)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Bot Engine dihentikan.")
			return
		case t := <-ticker.C:
			// Contoh data dummy harga live (nanti diambil dari koneksi MT5/API broker)
			mockBid := 1.08500
			mockAsk := 1.08510

			fmt.Printf("[%s] Memantau %s -> Bid: %.5f | Ask: %.5f\n", t.Format("15:04:05"), b.symbol, mockBid, mockAsk)

			// Simpan ke database secara asinkron (menggunakan goroutine/background context)
			go func() {
				bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				
				if err := b.repo.SaveTick(bgCtx, b.symbol, mockBid, mockAsk); err != nil {
					fmt.Printf("Error database log: %v\n", err)
				}
			}()
		}
	}
}