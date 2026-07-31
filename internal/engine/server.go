package engine

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type TickPayload struct {
	Symbol string  `json:"symbol"`
	Bid    float64 `json:"bid"`
	Ask    float64 `json:"ask"`
}

type APIServer struct {
	addr string
}

// Hapus referensi ke repository database
func NewAPIServer(addr string) *APIServer {
	return &APIServer{
		addr: addr,
	}
}

func (s *APIServer) StartServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/tick", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
			return
		}

		var payload TickPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
			return
		}

		// CETAK LANGSUNG KE TERMINAL, BUKAN KE DATABASE
		fmt.Printf("[LIVE TICK] %s | Bid: %.5f | Ask: %.5f\n", payload.Symbol, payload.Bid, payload.Ask)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "sukses"})
	})

	server := &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	return server.ListenAndServe()
}