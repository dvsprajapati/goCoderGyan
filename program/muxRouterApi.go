package main

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Create mux router
	router := mux.NewRouter()
	router.Use(logMiddleware)

	// Define route
	// router.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprintln(w, "Hello world")
	// }).Methods("GET")
	
	router.HandleFunc("/hello", HelloHandler).Methods("GET")

	// Start server in goroutine
	go func() {
		if err := http.ListenAndServe(":8080", router); err != nil {
			log.Fatal("Server failed:", err)
		}
	}()

	// Make request
	res, err := http.Get("http://localhost:8080/hello")
	if err != nil {
		log.Fatal("Request failed:", err)
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal("Failed to read response:", err)
	}

	fmt.Println("Response:", string(body))
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello world")
}
