package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Request struct {
	Message string `json:"message"`
	ID      int    `json:"id"`
}

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	ReqID   int    `json:"req_id"`
}

func main() {
	router := http.NewServeMux()

	router.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello world")
	})

	// POST handler
	// router.HandleFunc("POST /hello", func(w http.ResponseWriter, r *http.Request) {
	// 	body, err := io.ReadAll(r.Body)
	// 	if err != nil {
	// 		http.Error(w, "Failed to read body", http.StatusBadRequest)
	// 		//log.Fatal("Failed to read body:", err)
	// 		return
	// 	}
	// 	defer r.Body.Close()

	// 	//fmt.Fprintf(w, "Received POST data: %s\n", string(body))
	// 	fmt.Fprintln(w, string(body))
	// })

	// POST handler with JSON Decode + Encode
	router.HandleFunc("POST /hello", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var req Request

		// Decode JSON
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		// Prepare response
		resp := Response{
			Status:  "success",
			Message: req.Message,
			ReqID:   req.ID,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		//json.NewEncoder(w).Encode(resp);
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Println("Encode error:", err)
		}
	})

	// Wrap mux with middleware
	handler := logMiddleware(router)

	// Create custom server
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	// Channel for server errors
	serverErrors := make(chan error, 1)

	// Start server in goroutine
	go func() {
		log.Println("Server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// Give server small time to start (important)
	time.Sleep(500 * time.Millisecond)

	//// ---- Test GET request ----
	res, err := http.Get("http://localhost:8080/hello")
	if err != nil {
		log.Fatal("Request failed:", err)
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal("Failed to read response:", err)
	}
	fmt.Println(string(body))

	////Test POST request with bytes.Reader (simpler)
	// fmt.Println("=== Testing POST ===")
	// postData := []byte("Hello from POST request")
	// res, err = http.Post(
	// 	"http://localhost:8080/hello",
	// 	"text/plain",
	// 	bytes.NewReader(postData), // Simpler than io.NopCloser + strings.NewReader
	// )

	jsonData := []byte(`{"message":"Hello from JSON","id":101}`)
	res, err = http.Post(
		"http://localhost:8080/hello",
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	if err != nil {
		log.Fatal("POST failed:", err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	fmt.Println(string(body))

	// Parse and display the JSON response nicely
	var response Response
	if err := json.Unmarshal(body, &response); err == nil {
		fmt.Printf("Parsed response - Status: %s, Message: %s, ReqID: %d\n",
			response.Status, response.Message, response.ReqID)
	}

	// ---- Graceful Shutdown Logic ----

	// Create channel to listen for OS signals
	quit := make(chan os.Signal, 1)

	// Listen for interrupt & terminate signals
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("Server error: %v", err)
	case <-quit:
		// Create shutdown context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// Attempt graceful shutdown
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server forced to shutdown: %v", err)
		}
		fmt.Println("✅ Server exited properly")
	}
}

// -------- Middleware ----------
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
