package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	addr := env("EMX_MARKETDATA_ADDR", ":9080")
	baseURL := env("EMX_MARKETDATA_BASE_URL", "https://fapi.binance.com")
	proxy := env("EMX_MARKETDATA_PROXY", "")
	dataDir := env("EMX_MARKETDATA_DATA_DIR", "./data/marketdata")
	symbols := splitCSV(env("EMX_MARKETDATA_SYMBOLS", "BTCUSDT,ETHUSDT,WDCUSDT,STXXUSDT"))
	intervals := splitCSV(env("EMX_MARKETDATA_INTERVALS", "15m,1h,4h,1d"))
	refreshSec, _ := strconv.Atoi(env("EMX_MARKETDATA_REFRESH_SECONDS", "60"))
	if refreshSec < 5 {
		refreshSec = 5
	}
	store, err := NewStore(dataDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	fetcher := NewBinanceFetcher(proxy)
	fetcher.BaseURL = baseURL
	svc := NewService(fetcher, store, symbols, intervals, 0)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		if err := svc.Refresh(ctx); err != nil {
			log.Printf("initial refresh incomplete: %v", err)
		}
		ticker := time.NewTicker(time.Duration(refreshSec) * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			err := svc.Refresh(ctx)
			cancel()
			if err != nil {
				log.Printf("refresh incomplete: %v", err)
			}
		}
	}()

	srv := &http.Server{
		Addr:              addr,
		Handler:           NewHandler(svc),
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	log.Printf("%s listening %s (base=%s symbols=%s intervals=%s)", ServiceName, addr, baseURL, strings.Join(symbols, ","), strings.Join(intervals, ","))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server: %v", err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func NewHandler(svc *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": ServiceName})
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ready, failures := svc.Ready()
		code := http.StatusOK
		if !ready {
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, map[string]any{"ready": ready, "failures": failures})
	})
	mux.HandleFunc("/v1/snapshot", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		symbol := r.URL.Query().Get("symbol")
		interval := r.URL.Query().Get("interval")
		if !svc.allowed(symbol, interval) {
			http.Error(w, "unsupported symbol or interval", http.StatusBadRequest)
			return
		}
		snap, ok := svc.Snapshot(symbol, interval)
		if !ok {
			http.Error(w, "snapshot not fetched yet", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})
	return mux
}

func (s *Service) allowed(symbol, interval string) bool {
	if _, ok := intervalDurations[interval]; !ok {
		return false
	}
	for _, x := range s.Symbols {
		if x == symbol {
			for _, y := range s.Intervals {
				if y == interval {
					return true
				}
			}
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
