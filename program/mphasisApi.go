package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Key struct {
	ID      string    `json:"id"`
	Expires time.Time `json:"expires"`
}

var (
	store = make(map[string]Key)
	mu    sync.RWMutex
)

// Utility: check if expired
func isExpired(k Key) bool {
	return time.Now().After(k.Expires)
}

// ===================== HANDLERS =====================

// GET /keys
func GetKeys(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	var result []Key
	for _, k := range store {
		if !isExpired(k) {
			result = append(result, k)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

// GET /keys/{id}
func GetKey(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	mu.RLock()
	k, exists := store[id]
	mu.RUnlock()

	if !exists || isExpired(k) {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(k)
}

// POST /keys
func CreateKey(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Expires *time.Time `json:"expires"`
	}

	var req Request
	json.NewDecoder(r.Body).Decode(&req)

	var expiry time.Time
	if req.Expires == nil {
		expiry = time.Now().Add(1 * time.Hour)
	} else {
		expiry = *req.Expires
	}

	id := uuid.New().String()

	key := Key{
		ID:      id,
		Expires: expiry,
	}

	mu.Lock()
	store[id] = key
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // returning body → better than 204
	json.NewEncoder(w).Encode(key)
}

// DELETE /keys/{id}
func DeleteKey(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	mu.Lock()
	_, exists := store[id]
	if exists {
		delete(store, id)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	mu.Unlock()

	http.NotFound(w, r)
}

// ===================== MAIN =====================

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/keys", GetKeys).Methods("GET")
	r.HandleFunc("/keys/{id}", GetKey).Methods("GET")
	r.HandleFunc("/keys", CreateKey).Methods("POST")
	r.HandleFunc("/keys/{id}", DeleteKey).Methods("DELETE")

	http.ListenAndServe(":8080", r)
}



