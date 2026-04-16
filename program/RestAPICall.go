package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CallAPI is a generic function to call any REST API
func CallAPI(method string, url string, headers map[string]string, body []byte) ([]byte, int, error) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Create request
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, 0, err
	}

	// Add headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	return respBody, resp.StatusCode, nil
}

func main() {
	url := "https://jsonplaceholder.typicode.com/posts"

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	body := []byte(`{
		"title": "foo",
		"body": "bar",
		"userId": 1
	}`)

	resp, status, err := CallAPI("POST", url, headers, body)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Status:", status)
	fmt.Println("Response:", string(resp))
}
