package main

import (
	"context"
	"fmt"
	"log"
	"forex-core-engine/internal/config"
	"forex-core-engine/internal/database"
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

	// 3. Placeholder untuk Loop Utama Engine (Asinkron)
	fmt.Println("Engine siap berjalan secara asinkron. Menunggu sinyal pasar...")
	
	// Blok sementara agar aplikasi tidak langsung tertutup
	ctx := context.Background()
	var version string
	err = dbPool.QueryRow(ctx, "SELECT version()").Scan(&version)
	if err == nil {
		fmt.Printf("Versi Database Terdeteksi: %s\n", version)
	}
}