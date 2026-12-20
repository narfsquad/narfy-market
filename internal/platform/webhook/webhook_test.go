package webhook

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSend(t *testing.T) {
	tests := []struct {
		name string
		// statuses are the answers to consecutive attempts, the last one repeats.
		statuses     []int
		wantAttempts int
	}{
		{name: "delivered at once", statuses: []int{204}, wantAttempts: 1},
		{name: "retries server errors", statuses: []int{500, 429, 200}, wantAttempts: 3},
		{name: "gives up eventually", statuses: []int{503}, wantAttempts: 3},
		{name: "does not retry a rejected token", statuses: []int{401}, wantAttempts: 1},
		{name: "does not follow redirects", statuses: []int{307}, wantAttempts: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var attempts atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := int(attempts.Add(1))
				if got := r.Header.Get("X-Bot-Key"); got != "secret" {
					t.Errorf("token header = %q, want secret", got)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read body: %v", err)
				}
				if got := string(body); got != `{"text":"hello"}` {
					t.Errorf("body = %s", got)
				}
				w.Header().Set("Location", "/elsewhere")
				w.WriteHeader(tt.statuses[min(n, len(tt.statuses))-1])
			}))
			defer srv.Close()

			c := New(Config{URL: srv.URL, TokenHeader: "X-Bot-Key", Token: "secret"})
			c.backoff = []time.Duration{0, 0}
			c.Send(t.Context(), "hello")
			c.Wait(10 * time.Second)

			if got := int(attempts.Load()); got != tt.wantAttempts {
				t.Fatalf("attempts = %d, want %d", got, tt.wantAttempts)
			}
		})
	}
}

func TestDisabledClientDropsMessages(t *testing.T) {
	c := New(Config{})
	if c != nil {
		t.Fatal("a client without URL should be nil")
	}
	c.Send(t.Context(), "hello")
	c.Wait(time.Second)
}
