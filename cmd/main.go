package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	// 3. Inisialisasi Repository dan API Server
	repo := engine.NewRepository(dbPool)
	apiServer := engine.NewAPIServer(repo, ":8080")

	// 4. Jalankan HTTP Server di Goroutine terpisah agar tidak memblokir proses utama
	go func() {
		fmt.Println("Core Engine HTTP Server berjalan pada port :8080...")
		if err := apiServer.StartServer(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server HTTP error: %v", err)
		}
	}()

	// 5. Menunggu sinyal berhenti dari sistem operasi (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nMenerima sinyal shutdown, mematikan sistem dengan aman...")
	time.Sleep(1 * time.Second)
	fmt.Println("Engine berhasil dimatikan.")
}