package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gorilla/mux"
)

//go:embed static/*
var staticFiles embed.FS

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Store struct {
	Data []KeyValue `json:"data"`
}

const (
	USERNAME = "superadmin"
	PASSWORD = "cb939d8bd4ad678"
)

var DATA_FILE = "./data/store.json"

var store Store

func main() {
	// Set data file path based on environment
	if os.Getenv("DOCKER") == "true" {
		DATA_FILE = "/app/data/store.json"
	}

	// Ensure data directory exists
	os.MkdirAll(filepath.Dir(DATA_FILE), 0755)

	// Load existing data
	loadStore()

	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/login", loginHandler).Methods("POST")
	api.HandleFunc("/store", getStoreHandler).Methods("GET")
	api.HandleFunc("/store", addKeyValueHandler).Methods("POST")
	api.HandleFunc("/store/{key}", deleteKeyHandler).Methods("DELETE")

	// Serve index.html for root and /ui/ paths
	r.HandleFunc("/", serveIndex).Methods("GET")
	r.HandleFunc("/ui/", serveIndex).Methods("GET")
	r.HandleFunc("/ui", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ui/", http.StatusMovedPermanently)
	}).Methods("GET")

	// Serve static files (CSS, JS) with specific paths
	r.HandleFunc("/app.js", serveStaticFile("app.js")).Methods("GET")
	r.HandleFunc("/styles.css", serveStaticFile("styles.css")).Methods("GET")

	// Catch-all for other paths - serve index.html (SPA behavior)
	r.PathPrefix("/").HandlerFunc(serveIndex).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 Unified Key-Value Store starting on port %s\n", port)
	fmt.Printf("📱 Frontend: http://localhost:%s\n", port)
	fmt.Printf("🔌 API: http://localhost:%s/api\n", port)

	log.Fatal(http.ListenAndServe(":"+port, r))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	indexContent, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		log.Printf("Error reading index.html: %v", err)
		http.Error(w, "Frontend not available", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexContent)
}

func serveStaticFile(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		content, err := staticFiles.ReadFile("static/" + filename)
		if err != nil {
			log.Printf("Error reading %s: %v", filename, err)
			http.NotFound(w, r)
			return
		}

		// Set appropriate content type
		switch filepath.Ext(filename) {
		case ".css":
			w.Header().Set("Content-Type", "text/css")
		case ".js":
			w.Header().Set("Content-Type", "application/javascript")
		}

		w.Write(content)
	}
}
func loadStore() {
	data, err := os.ReadFile(DATA_FILE)
	if err != nil {
		// File doesn't exist, initialize empty store
		store = Store{Data: []KeyValue{}}
		saveStore()
		return
	}

	err = json.Unmarshal(data, &store)
	if err != nil {
		log.Printf("Error loading store: %v", err)
		store = Store{Data: []KeyValue{}}
	}
}

func saveStore() {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		log.Printf("Error marshaling store: %v", err)
		return
	}

	err = os.WriteFile(DATA_FILE, data, 0644)
	if err != nil {
		log.Printf("Error saving store: %v", err)
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Username == USERNAME && req.Password == PASSWORD {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid credentials"})
	}
}

func getStoreHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store)
}

func addKeyValueHandler(w http.ResponseWriter, r *http.Request) {
	var kv KeyValue
	if err := json.NewDecoder(r.Body).Decode(&kv); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if kv.Key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}

	// Check if key already exists, update if it does
	for i, item := range store.Data {
		if item.Key == kv.Key {
			store.Data[i].Value = kv.Value
			saveStore()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Key updated"})
			return
		}
	}

	// Add new key-value pair
	store.Data = append(store.Data, kv)
	saveStore()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Key added"})
}

func deleteKeyHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]

	for i, item := range store.Data {
		if item.Key == key {
			store.Data = append(store.Data[:i], store.Data[i+1:]...)
			saveStore()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Key deleted"})
			return
		}
	}

	http.Error(w, "Key not found", http.StatusNotFound)
}
