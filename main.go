package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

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

type Snippet struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Code  string `json:"code"`
}

type Store struct {
	Data     []KeyValue `json:"data"`
	Snippets []Snippet  `json:"snippets"`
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

	// File management routes
	api.HandleFunc("/files", uploadFileHandler).Methods("POST")
	api.HandleFunc("/files", getFilesHandler).Methods("GET")
	api.HandleFunc("/files/{filename}", deleteFileHandler).Methods("DELETE")

	// Image management routes
	api.HandleFunc("/images", uploadImageHandler).Methods("POST")
	api.HandleFunc("/images", getImagesHandler).Methods("GET")
	api.HandleFunc("/images/{filename}", deleteImageHandler).Methods("DELETE")

	// Code snippet management routes
	api.HandleFunc("/snippets", addSnippetHandler).Methods("POST")
	api.HandleFunc("/snippets", getSnippetsHandler).Methods("GET")
	api.HandleFunc("/snippets/{id}", deleteSnippetHandler).Methods("DELETE")

	// Serve uploaded files and images
	r.PathPrefix("/files/").Handler(http.StripPrefix("/files/", http.FileServer(http.Dir(filepath.Join(filepath.Dir(DATA_FILE), "files")))))
	r.PathPrefix("/images/").Handler(http.StripPrefix("/images/", http.FileServer(http.Dir(filepath.Join(filepath.Dir(DATA_FILE), "images")))))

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
		store = Store{Data: []KeyValue{}, Snippets: []Snippet{}}
		saveStore()
		return
	}

	err = json.Unmarshal(data, &store)
	if err != nil {
		log.Printf("Error loading store: %v", err)
		store = Store{Data: []KeyValue{}, Snippets: []Snippet{}}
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

// Helper to manage files
func handleUpload(w http.ResponseWriter, r *http.Request, subDir string) {
	r.ParseMultipartForm(10 << 20) // 10 MB max

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Create directory if not exists
	uploadDir := filepath.Join(filepath.Dir(DATA_FILE), subDir)
	os.MkdirAll(uploadDir, 0755)

	dstPath := filepath.Join(uploadDir, handler.Filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Error creating file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Error saving file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "File uploaded successfully", "filename": handler.Filename})
}

func handleDelete(w http.ResponseWriter, r *http.Request, subDir string) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	filePath := filepath.Join(filepath.Dir(DATA_FILE), subDir, filename)
	if err := os.Remove(filePath); err != nil {
		http.Error(w, "File not found or could not be deleted", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "File deleted"})
}

func listFiles(w http.ResponseWriter, subDir string) {
	dir := filepath.Join(filepath.Dir(DATA_FILE), subDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		// Directory might not exist yet, return empty list
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]string{})
		return
	}

	files := []string{}
	for _, e := range entries {
		if !e.IsDir() {
			files = append(files, e.Name())
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

// Handlers for Files
func uploadFileHandler(w http.ResponseWriter, r *http.Request) {
	handleUpload(w, r, "files")
}

func deleteFileHandler(w http.ResponseWriter, r *http.Request) {
	handleDelete(w, r, "files")
}

func getFilesHandler(w http.ResponseWriter, r *http.Request) {
	listFiles(w, "files")
}

// Handlers for Images
func uploadImageHandler(w http.ResponseWriter, r *http.Request) {
	handleUpload(w, r, "images")
}

func deleteImageHandler(w http.ResponseWriter, r *http.Request) {
	handleDelete(w, r, "images")
}

func getImagesHandler(w http.ResponseWriter, r *http.Request) {
	listFiles(w, "images")
}

// Handlers for Snippets
func addSnippetHandler(w http.ResponseWriter, r *http.Request) {
	var s Snippet
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	s.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	store.Snippets = append(store.Snippets, s)
	saveStore()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Snippet added", "id": s.ID})
}

func deleteSnippetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	for i, s := range store.Snippets {
		if s.ID == id {
			store.Snippets = append(store.Snippets[:i], store.Snippets[i+1:]...)
			saveStore()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Snippet deleted"})
			return
		}
	}
	http.Error(w, "Snippet not found", http.StatusNotFound)
}

func getSnippetsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.Snippets)
}
