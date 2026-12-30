package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerRejectsBadRequests(t *testing.T) {
	handler := (&ServerConfig{ListenToken: "s3cret"}).secretsHandler(context.Background())

	tests := []struct {
		name, auth, body string
		want             int
	}{
		{"missing token", "", "{}", http.StatusUnauthorized},
		{"wrong token", "Bearer nope", "{}", http.StatusUnauthorized},
		{"valid token without input", "Bearer s3cret", "{}", http.StatusBadRequest},
		{"oversized body", "Bearer s3cret", `{"applicationSetName":"` + strings.Repeat("a", maxRequestBodyBytes) + `"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/getparams.execute", strings.NewReader(tt.body))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Authorization", tt.auth)
			w := httptest.NewRecorder()
			handler(w, r)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}
