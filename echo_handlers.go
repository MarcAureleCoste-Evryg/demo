package main

import (
	"encoding/json"
	"io"
	"net/http"

	"butler-demo/echo"
)

// EchoResponse represents the JSON payload returned by the echo handler.
type EchoResponse struct {
	Message string `json:"message"`
}

// echoHandler handles GET and POST requests, echoing the input back in a JSON response.
func echoHandler(w http.ResponseWriter, r *http.Request) {
	var message string

	if r.Method == http.MethodPost {
		var body []byte
		var err error
		if r.Body != nil {
			body, err = io.ReadAll(r.Body)
		}
		if err == nil && len(body) > 0 {
			// Try to parse as JSON first
			var req EchoResponse
			if err := json.Unmarshal(body, &req); err == nil && req.Message != "" {
				message = req.Message
			} else {
				// Fallback to raw body string
				message = string(body)
			}
		} else {
			message = r.URL.Query().Get("message")
		}
	} else if r.Method == http.MethodGet {
		message = r.URL.Query().Get("message")
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	echoed := echo.Echo(message)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	resp := EchoResponse{Message: echoed}
	_ = json.NewEncoder(w).Encode(resp)
}
