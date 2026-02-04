package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"visblaze/internal/cis"
	"visblaze/internal/collector"
)

type DataStore struct {
	mu          sync.RWMutex
	HostInfo    *collector.HostInfo
	Packages    []collector.Package
	CISResults  []cis.CheckResult
	LastUpdated string
}

var Store = &DataStore{}

func StartServer(port string) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/host", handleHost)
	mux.HandleFunc("/api/v1/packages", handlePackages)
	mux.HandleFunc("/api/v1/cis", handleCIS)
	mux.HandleFunc("/", handleStatic) // Serve simple frontend

	server := &http.Server{
		Addr:    ":" + port,
		Handler: enableCORS(mux),
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			// In production, handle graceful shutdown
		}
	}()
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleHost(w http.ResponseWriter, r *http.Request) {
	Store.mu.RLock()
	defer Store.mu.RUnlock()
	json.NewEncoder(w).Encode(Store.HostInfo)
}

func handlePackages(w http.ResponseWriter, r *http.Request) {
	Store.mu.RLock()
	defer Store.mu.RUnlock()
	json.NewEncoder(w).Encode(Store.Packages)
}

func handleCIS(w http.ResponseWriter, r *http.Request) {
	Store.mu.RLock()
	defer Store.mu.RUnlock()
	json.NewEncoder(w).Encode(Store.CISResults)
}

func handleStatic(w http.ResponseWriter, r *http.Request) {
	// Serve index.html from ./web or embedded
	// For MVP, we'll try to serve file system ./web
	http.FileServer(http.Dir("./web")).ServeHTTP(w, r)
}

func UpdateStore(host *collector.HostInfo, pkgs []collector.Package, cisRes []cis.CheckResult) {
	Store.mu.Lock()
	defer Store.mu.Unlock()
	Store.HostInfo = host
	Store.Packages = pkgs
	Store.CISResults = cisRes
	Store.LastUpdated = "now" // timestamp
}
