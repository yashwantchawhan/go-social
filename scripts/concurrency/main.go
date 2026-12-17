package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type UpdatePostPayload struct {
	Title   *string `json:"title,omitempty"`
	Content *string `json:"content,omitempty"`
}

var client = &http.Client{
	Timeout: 10 * time.Second,
}

func updatePost(
	user string,
	postID int,
	payload UpdatePostPayload,
	start <-chan struct{},
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	// Wait until both requests are ready to start.
	<-start

	url := fmt.Sprintf(
		"http://localhost:3000/v1/posts/%d",
		postID,
	)

	body, err := json.Marshal(payload)

	if err != nil {
		fmt.Println(user, "marshal error:", err)
		return
	}

	req, err := http.NewRequest(
		http.MethodPatch,
		url,
		bytes.NewBuffer(body),
	)

	if err != nil {
		fmt.Println(user, "request error:", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)

	if err != nil {
		fmt.Println(user, "HTTP error:", err)
		return
	}

	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Println(user, "response error:", err)
		return
	}

	fmt.Printf(
		"\n%s\nStatus: %s\nResponse: %s\n",
		user,
		resp.Status,
		string(responseBody),
	)
}

func main() {
	var wg sync.WaitGroup

	// Use an existing post ID.
	postID := 6

	title := "NEW TITLE FROM USER A"
	content := "NEW CONTENT FROM USER B"

	start := make(chan struct{})

	wg.Add(2)

	go updatePost(
		"User A",
		postID,
		UpdatePostPayload{Title: &title},
		start,
		&wg,
	)

	go updatePost(
		"User B",
		postID,
		UpdatePostPayload{Content: &content},
		start,
		&wg,
	)

	// Release both goroutines.
	close(start)

	// Wait for both requests to complete.
	wg.Wait()

	fmt.Println("\nConcurrency test completed.")
}
