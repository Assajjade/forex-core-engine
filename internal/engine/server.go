package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// TickPayload adalah struktur data yang dikirimkan oleh skrip Python MT5 Bridge
type TickPayload struct {
	Symbol string  `json:"symbol"`
	Bid    float64 `json:"bid"`
	Ask    float64 `json:"ask"`
}

type APIServer struct {
	repo *Repository
	addr string
}

func NewAPIServer(repo *Repository, addr string) *APIServer {
	return &APIServer{
		repo: repo,
		addr: addr,
	}
}

// StartServer menjalankan HTTP server untuk menerima data dari Python
func (s *APIServer) StartServer() error {
	mux := http.NewServeMux()

	// Endpoint untuk menerima tick harga
	mux.HandleFunc("/api/v1/tick", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
			return
		}

		var payload TickPayload
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&payload); err != nil {
			http.Error(w, "Format JSON tidak valid: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Simpan ke PostgreSQL secara asinkron menggunakan goroutine
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			
			_ = s.repo.SaveTick(ctx, payload.Symbol, payload.Bid, payload.Ask)
		}()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "sukses", "message": "tick diterima"})
	})

	server := &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	return server.ListenAndServe()
}