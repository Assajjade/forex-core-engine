package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"forex-core-engine/internal/config"
	"forex-core-engine/internal/database"
	"forex-core-engine/internal/engine"
)

func main() {
	fmt.Println("Memulai Forex Core Engine (Golang)...")

	// 1. Muat Konfigurasi
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}

	// 2. Hubungkan ke Database PostgreSQL
	dbPool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Kesalahan database: %v", err)
	}
	defer dbPool.Close()

	// 3. Konteks untuk manajemen siklus hidup aplikasi (Graceful Shutdown)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 4. Inisialisasi dan Jalankan Bot Engine untuk pair EURUSD
	bot := engine.NewBotEngine(dbPool, "EURUSD")
	go bot.Start(ctx)

	// 5. Menunggu sinyal berhenti dari sistem operasi (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nMenerima sinyal shutdown, mematikan sistem dengan aman...")
	cancel()
	
	// Beri waktu sejenak untuk proses latar belakang membersihkan diri
	fmt.Println("Engine berhasil dimatikan.")
}