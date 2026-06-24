package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"butler-demo/shared"
)

type Response struct {
	Message string `json:"message"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	resp := Response{Message: "Hello World!"}
	json.NewEncoder(w).Encode(resp)
}

func answerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	responseNumber := 79 + shared.GetAnswer()
	resp := Response{Message: strconv.Itoa(responseNumber)}
	json.NewEncoder(w).Encode(resp)
}
