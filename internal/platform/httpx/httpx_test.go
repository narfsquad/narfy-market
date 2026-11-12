package httpx_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/httpx"
)

type body struct {
	Side   *string `json:"side,omitempty" validate:"omitempty,oneof=yes no"`
	Amount int64   `json:"amount"         validate:"required,gt=0"`
}

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) httpx.Problem {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("content type = %q", ct)
	}
	var p httpx.Problem
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return p
}

func TestDecodeValidation(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
		wantCode    string
		wantField   string
	}{
		{name: "valid", contentType: "application/json", body: `{"side":"yes","amount":5}`},
		{name: "wrong media type", contentType: "text/plain", body: `{}`, wantStatus: 415, wantCode: "unsupported_media_type"},
		{name: "malformed", contentType: "application/json", body: `{"amount":`, wantStatus: 400, wantCode: "invalid_body"},
		{name: "unknown field", contentType: "application/json", body: `{"amount":5,"foo":1}`, wantStatus: 400, wantCode: "invalid_body"},
		{name: "invalid side", contentType: "application/json", body: `{"side":"maybe","amount":5}`, wantStatus: 400, wantCode: "validation_failed", wantField: "side"},
		{name: "zero amount", contentType: "application/json", body: `{"side":"yes","amount":0}`, wantStatus: 400, wantCode: "validation_failed", wantField: "amount"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			_, err := httpx.Decode[body](rec, req)
			if tt.wantCode == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantCode == "" {
				return
			}

			httpx.Error(rec, req, err)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			p := decodeProblem(t, rec)
			if p.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", p.Code, tt.wantCode)
			}
			if tt.wantField != "" && (len(p.Errors) != 1 || p.Errors[0].Field != tt.wantField) {
				t.Fatalf("errors = %+v, want field %q", p.Errors, tt.wantField)
			}
		})
	}
}

func TestDomainErrorsMapToStatus(t *testing.T) {
	tests := map[*domain.Error]int{
		domain.ErrMarketNotFound:    http.StatusNotFound,
		domain.ErrMarketClosed:      http.StatusConflict,
		domain.ErrInsufficientFunds: http.StatusUnprocessableEntity,
		domain.ErrForbidden:         http.StatusForbidden,
	}
	for err, want := range tests {
		rec := httptest.NewRecorder()
		httpx.Error(rec, httptest.NewRequest(http.MethodGet, "/", http.NoBody), err)
		if rec.Code != want {
			t.Errorf("%s: status = %d, want %d", err.Code, rec.Code, want)
		}
	}
}
