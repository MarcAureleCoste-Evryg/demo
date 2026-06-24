package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculatorEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		url        string
		wantStatus int
		wantResult int
		wantError  string
	}{
		{
			name:       "Add valid",
			handler:    addHandler,
			url:        "/add?a=10&b=20",
			wantStatus: http.StatusOK,
			wantResult: 30,
		},
		{
			name:       "Sub valid",
			handler:    subHandler,
			url:        "/sub?a=15&b=5",
			wantStatus: http.StatusOK,
			wantResult: 10,
		},
		{
			name:       "Mult valid",
			handler:    multHandler,
			url:        "/mult?a=6&b=7",
			wantStatus: http.StatusOK,
			wantResult: 42,
		},
		{
			name:       "Div valid",
			handler:    divHandler,
			url:        "/div?a=20&b=4",
			wantStatus: http.StatusOK,
			wantResult: 5,
		},
		{
			name:       "Div by zero",
			handler:    divHandler,
			url:        "/div?a=20&b=0",
			wantStatus: http.StatusBadRequest,
			wantError:  "division by zero",
		},
		{
			name:       "Missing param a",
			handler:    addHandler,
			url:        "/add?b=5",
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid or missing parameter a",
		},
		{
			name:       "Invalid param b",
			handler:    addHandler,
			url:        "/add?a=5&b=abc",
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid or missing parameter b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", tt.url, nil)
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			rr := httptest.NewRecorder()
			tt.handler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rr.Code)
			}

			var resp CalcResponse
			err = json.NewDecoder(rr.Body).Decode(&resp)
			if err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if tt.wantError != "" {
				if resp.Error != tt.wantError {
					t.Errorf("expected error %q, got %q", tt.wantError, resp.Error)
				}
			} else {
				if resp.Result != tt.wantResult {
					t.Errorf("expected result %d, got %d", tt.wantResult, resp.Result)
				}
			}
		})
	}
}

func TestEchoEndpoint(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		url         string
		body        string
		contentType string
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "GET with message query param",
			method:      "GET",
			url:         "/hook?message=hello_get",
			wantStatus:  http.StatusOK,
			wantMessage: "hello_get",
		},
		{
			name:        "POST with JSON body",
			method:      "POST",
			url:         "/hook",
			body:        `{"message":"hello_json_post"}`,
			contentType: "application/json",
			wantStatus:  http.StatusOK,
			wantMessage: "hello_json_post",
		},
		{
			name:        "POST with plain text body",
			method:      "POST",
			url:         "/hook",
			body:        `hello_text_post`,
			contentType: "text/plain",
			wantStatus:  http.StatusOK,
			wantMessage: "hello_text_post",
		},
		{
			name:        "POST with empty body but query param",
			method:      "POST",
			url:         "/hook?message=hello_fallback",
			wantStatus:  http.StatusOK,
			wantMessage: "hello_fallback",
		},
		{
			name:        "Method not allowed",
			method:      "DELETE",
			url:         "/hook",
			wantStatus:  http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bodyReader io.Reader
			if tt.body != "" {
				bodyReader = strings.NewReader(tt.body)
			}
			req, err := http.NewRequest(tt.method, tt.url, bodyReader)
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			rr := httptest.NewRecorder()
			echoHandler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rr.Code)
			}

			if tt.wantStatus == http.StatusOK {
				var resp EchoResponse
				err = json.NewDecoder(rr.Body).Decode(&resp)
				if err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.Message != tt.wantMessage {
					t.Errorf("expected message %q, got %q", tt.wantMessage, resp.Message)
				}
			}
		})
	}
}

