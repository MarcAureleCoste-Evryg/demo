package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"butler-demo/calc"
)

// CalcResponse represents the JSON payload returned by calculator handlers.
type CalcResponse struct {
	Result int    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

func parseParams(r *http.Request) (int, int, error) {
	aStr := r.URL.Query().Get("a")
	bStr := r.URL.Query().Get("b")

	a, err := strconv.Atoi(aStr)
	if err != nil {
		return 0, 0, errors.New("invalid or missing parameter a")
	}

	b, err := strconv.Atoi(bStr)
	if err != nil {
		return 0, 0, errors.New("invalid or missing parameter b")
	}

	return a, b, nil
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	a, b, err := parseParams(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, CalcResponse{Error: err.Error()})
		return
	}

	res := calc.Add(a, b)
	writeJSON(w, http.StatusOK, CalcResponse{Result: res})
}

func subHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	a, b, err := parseParams(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, CalcResponse{Error: err.Error()})
		return
	}

	res := calc.Sub(a, b)
	writeJSON(w, http.StatusOK, CalcResponse{Result: res})
}

func multHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	a, b, err := parseParams(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, CalcResponse{Error: err.Error()})
		return
	}

	res := calc.Mult(a, b)
	writeJSON(w, http.StatusOK, CalcResponse{Result: res})
}

func divHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	a, b, err := parseParams(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, CalcResponse{Error: err.Error()})
		return
	}

	res, err := calc.Div(a, b)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, CalcResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, CalcResponse{Result: res})
}
