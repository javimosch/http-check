package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: http-check <url>")
		fmt.Fprintln(os.Stderr, "Returns: HTTP status code and response time in milliseconds")
		os.Exit(1)
	}

	url := os.Args[1]
	client := &http.Client{Timeout: 15 * time.Second}
	start := time.Now()

	resp, err := client.Get(url)
	duration := time.Since(start).Milliseconds()

	if err != nil {
		fmt.Printf(`{"url":"%s","status":0,"error":"%v","ms":%d}`, url, err, duration)
		fmt.Println()
		os.Exit(1)
	}
	defer resp.Body.Close()

	fmt.Printf(`{"url":"%s","status":%d,"ms":%d}`, url, resp.StatusCode, duration)
	fmt.Println()
}
