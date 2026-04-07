//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/syumai/workers"
	"github.com/syumai/workers/cloudflare/ai"
)

type GeminiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GeminiRequest struct {
	Messages            []GeminiMessage `json:"messages"`
	MaxCompletionTokens int             `json:"max_tokens"`
	Stream              bool            `json:"stream"`
}

func createMessages(prompt string) []GeminiMessage {
	return []GeminiMessage{
		{
			Role:    "system",
			Content: "You are a friendly assistant",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}
}

type GeminiAPIRequest struct {
	Prompt string `json:"prompt"`
}

// Server represents the HTTP server for the speech verbatim service.
type Server struct {
	AI *ai.AI
}

func (s *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	gAPIRequest := &GeminiAPIRequest{}
	err := json.NewDecoder(req.Body).Decode(gAPIRequest)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	geminiRequest := GeminiRequest{
		Messages:            createMessages(gAPIRequest.Prompt),
		MaxCompletionTokens: 100,
		Stream:              true,
	}
	stream, errCh, err := s.AI.RunStream("@cf/meta/llama-3.1-8b-instruct-fp8", geminiRequest)
	println("Stream created, waiting for data...")
	if err != nil {
		http.Error(w, "AI processing error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")

	w.WriteHeader(200)

ReadLoop:
	for {
		select {
		case msg, ok := <-stream:
			if ok {
				w.Write([]byte(msg))
			} else {
				break ReadLoop
			}
		case err := <-errCh:
			fmt.Fprintf(w, "error: %s", err.Error())
			break ReadLoop
		}
	}

}

func main() {
	ai, err := ai.New("AI")
	if err != nil {
		panic(err)
	}

	server := &Server{
		AI: ai,
	}

	http.HandleFunc("/", server.ServeHTTP)

	workers.Serve(nil) // use http.DefaultServeMux
}
