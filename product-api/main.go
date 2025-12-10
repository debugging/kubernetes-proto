package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

const version = "1.0.0"

type ProductResponse struct {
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

func productHandler(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("product_id")

	// Call inventory-api
	inventoryURL := os.Getenv("INVENTORY_API_URL")
	if inventoryURL == "" {
		inventoryURL = "http://localhost:8081"
	}

	resp, err := http.Get(fmt.Sprintf("%s/api/inventory/%s", inventoryURL, productID))
	if err != nil {
		http.Error(w, "failed to fetch inventory", http.StatusInternalServerError)
		log.Printf("Error calling inventory-api: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, "inventory service error", http.StatusInternalServerError)
		return
	}

	var inventoryResp ProductResponse
	if err := json.NewDecoder(resp.Body).Decode(&inventoryResp); err != nil {
		http.Error(w, "failed to decode inventory response", http.StatusInternalServerError)
		log.Printf("Error decoding response: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(inventoryResp)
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

	mux.HandleFunc("GET /api/product/health", healthHandler)
	mux.HandleFunc("GET /api/product/{product_id}", productHandler)
	mux.HandleFunc("GET /api/product/version", versionHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	addr := ":" + port
	log.Printf("Product API starting on port %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
