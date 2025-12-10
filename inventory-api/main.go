package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

const version = "1.0.0"

type InventoryResponse struct {
	ProductID      string `json:"product_id"`
	InventoryLevel int    `json:"inventory_level"`
}

type VersionResponse struct {
	Version string `json:"version"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
}

func inventoryHandler(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("product_id")

	response := InventoryResponse{
		ProductID:      productID,
		InventoryLevel: 100, // Mock inventory level
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	response := VersionResponse{
		Version: version,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/inventory/health", healthHandler)
	mux.HandleFunc("GET /api/inventory/{product_id}", inventoryHandler)
	mux.HandleFunc("GET /api/inventory/version", versionHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	addr := ":" + port
	log.Printf("Inventory API starting on port %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
