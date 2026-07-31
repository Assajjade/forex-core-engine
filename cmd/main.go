package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forex-core-engine/internal/engine"
)

func main() {
	fmt.Println("Memulai Forex Core Engine (Mode Demo - Tanpa Database)...")

	// Inisialisasi API Server tanpa Repository Database
	apiServer := engine.NewAPIServer(":8080")

	go func() {
		fmt.Println("Server HTTP siap menerima data di port :8080...")
		if err := apiServer.StartServer(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server HTTP error: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nMematikan sistem...")
	time.Sleep(1 * time.Second)
	fmt.Println("Engine berhasil dimatikan.")
}