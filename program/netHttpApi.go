package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Request struct {
	Message string `json:"message"`
	ID      int    `json:"id"`
}

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	ReqID   int    `json:"req_id"` // Fixed: Added JSON tag and consistent naming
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
	//  fmt.Fprintln(w, string(body))
	// })

	// POST handler with JSON Decode + Encode
	router.HandleFunc("POST /hello", func(w http.ResponseWriter, r *http.Request) {
		var req Request

		// Decode JSON request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON Body", http.StatusBadRequest)
			//log.Fatal("Failed to read body:", err)
			return
		}
		defer r.Body.Close()

		// Prepare response
		resp := Response{
			Status:  "success",
			Message: req.Message,
			ReqID:   req.ID,
		}

		// Encode JSON response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Fixed: Check for encoding errors
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
	})

	// Wrap mux with middleware
	handler := logMiddleware(router)

	// Start server in background
	go func() {
		if err := http.ListenAndServe(":8080", handler); err != nil {
			log.Fatal("Server failed:", err)
		}
	}()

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

	// Test POST request with bytes.Reader (simpler)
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
	body, err = io.ReadAll(res.Body)
	if err != nil {
		log.Fatal("Failed to read POST response:", err)
	}
	res.Body.Close()
	fmt.Println(string(body))

	// Parse and display the JSON response nicely
	var response Response
	if err := json.Unmarshal(body, &response); err == nil {
		fmt.Printf("Parsed response - Status: %s, Message: %s, ReqID: %d\n",
			response.Status, response.Message, response.ReqID)
	}

	// Server will keep running
	select {} // Block forever
}

// -------- Middleware ----------
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
