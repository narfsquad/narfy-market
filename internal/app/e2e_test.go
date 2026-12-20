package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store/storetest"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

const (
	startingBalance = 1000
	freeStake       = 50
)

// testClient talks to a real HTTP server and keeps cookies like a browser.
type testClient struct {
	t    *testing.T
	base string
	http *http.Client
}

func newTestServer(t *testing.T, devLogin bool) *testClient {
	t.Helper()
	st := storetest.New(t)
	m := metrics.New("test", nil)
	authService := auth.NewService(st, nil, m, auth.Config{
		StartingBalance: startingBalance,
		SessionTTL:      24 * time.Hour,
	})
	srv := httptest.NewServer(newRouter("test", st.DB(), m, handlers{
		auth:   auth.NewHandler(authService, auth.HandlerConfig{DevLoginEnabled: devLogin}),
		user:   user.NewHandler(user.NewService(st, m)),
		market: market.NewHandler(market.NewService(st, m, market.Config{FreeStake: freeStake})),
	}))
	t.Cleanup(srv.Close)
	return (&testClient{t: t, base: srv.URL}).newSession()
}

// newSession returns a client for the same server with its own cookie jar.
func (c *testClient) newSession() *testClient {
	c.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		c.t.Fatal(err)
	}
	return &testClient{t: c.t, base: c.base, http: &http.Client{Jar: jar}}
}

func (c *testClient) do(method, path string, body any, headers ...string) (int, map[string]any) {
	c.t.Helper()
	var reader io.Reader = http.NoBody
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			c.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(c.t.Context(), method, c.base+path, reader)
	if err != nil {
		c.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	var out map[string]any
	if len(raw) > 0 && strings.Contains(resp.Header.Get("Content-Type"), "json") {
		if err := json.Unmarshal(raw, &out); err != nil {
			c.t.Fatalf("decode %s: %v", raw, err)
		}
	}
	return resp.StatusCode, out
}

func (c *testClient) login(username string, admin bool) {
	c.t.Helper()
	status, body := c.do(http.MethodPost, "/api/v1/auth/dev/login", map[string]any{"username": username, "admin": admin})
	expect(c.t, "login "+username, status, http.StatusNoContent, body)
}

func (c *testClient) expectBalance(want float64) {
	c.t.Helper()
	status, body := c.do(http.MethodGet, "/api/v1/me", nil)
	expect(c.t, "me", status, http.StatusOK, body)
	if body["balance"] != want {
		c.t.Fatalf("balance = %v, want %v", body["balance"], want)
	}
}

func expect(t *testing.T, name string, got, want int, body map[string]any) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: status %d, want %d (%v)", name, got, want, body)
	}
}

func expectCode(t *testing.T, name string, body map[string]any, want string) {
	t.Helper()
	if body["code"] != want {
		t.Fatalf("%s: code %v, want %s", name, body["code"], want)
	}
}

func TestEndToEnd(t *testing.T) {
	t.Parallel()
	admin := newTestServer(t, true)
	alice := admin.newSession()
	bob := admin.newSession()

	status, body := alice.do(http.MethodPost, "/api/v1/auth/dev/login", map[string]any{"username": "bad name"})
	expect(t, "invalid username", status, http.StatusBadRequest, body)

	admin.login("boss", true)
	alice.login("alice", false)
	bob.login("bob", false)
	u, err := url.Parse(alice.base)
	if err != nil {
		t.Fatal(err)
	}
	cookies := alice.http.Jar.Cookies(u)
	if len(cookies) != 1 || cookies[0].Name != "narfy_session" {
		t.Fatalf("session cookie not set: %v", cookies)
	}
	alice.expectBalance(startingBalance)

	draft := map[string]any{
		"kind": "binary", "title": "Will it snow?", "description": "",
		"closesAt": time.Now().Add(time.Hour),
	}
	status, body = alice.do(http.MethodPost, "/api/v1/admin/markets", draft)
	expect(t, "user creates market", status, http.StatusForbidden, body)
	expectCode(t, "user creates market", body, "forbidden")

	status, body = admin.do(http.MethodPost, "/api/v1/admin/markets", draft)
	expect(t, "admin creates market", status, http.StatusCreated, body)
	id, ok := body["id"].(float64)
	if !ok {
		t.Fatalf("market without id: %v", body)
	}
	marketPath := "/markets/" + strconv.FormatInt(int64(id), 10)
	wagers := "/api/v1" + marketPath + "/wagers"

	status, body = alice.do(http.MethodPost, wagers, map[string]any{"side": "yes", "amount": 100})
	expect(t, "missing idempotency key", status, http.StatusBadRequest, body)
	expectCode(t, "missing idempotency key", body, "idempotency_key_required")

	const aliceKey = "11111111-1111-4111-8111-111111111111"
	status, body = alice.do(http.MethodPost, wagers, map[string]any{"side": "yes", "amount": 100}, "Idempotency-Key", aliceKey)
	expect(t, "alice bets", status, http.StatusCreated, body)
	// A retry with the same key must not charge twice.
	status, body = alice.do(http.MethodPost, wagers, map[string]any{"side": "yes", "amount": 100}, "Idempotency-Key", aliceKey)
	expect(t, "alice retries", status, http.StatusOK, body)
	if body["replayed"] != true {
		t.Fatalf("retry was not replayed: %v", body)
	}
	alice.expectBalance(950) // 50 of the 100 are on the house

	// The portfolio page splits bets into open and settled by marketStatus.
	status, body = alice.do(http.MethodGet, "/api/v1/me/positions", nil)
	expect(t, "portfolio", status, http.StatusOK, body)
	items, _ := body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("portfolio: %v", body)
	}
	if position, _ := items[0].(map[string]any); position["marketStatus"] != "open" {
		t.Fatalf("portfolio position is not open: %v", position)
	}

	status, body = bob.do(http.MethodPost, wagers, map[string]any{"side": "no", "amount": 5000},
		"Idempotency-Key", "22222222-2222-4222-8222-222222222222")
	expect(t, "bob overspends", status, http.StatusUnprocessableEntity, body)
	expectCode(t, "bob overspends", body, "insufficient_funds")
	status, body = bob.do(http.MethodPost, wagers, map[string]any{"side": "no", "amount": 300},
		"Idempotency-Key", "33333333-3333-4333-8333-333333333333")
	expect(t, "bob bets", status, http.StatusCreated, body)

	resolve := "/api/v1/admin" + marketPath + "/resolve"
	status, body = bob.do(http.MethodPost, resolve, map[string]any{"outcome": "no"})
	expect(t, "user resolves market", status, http.StatusForbidden, body)
	status, body = admin.do(http.MethodPost, resolve, map[string]any{"outcome": "yes"})
	expect(t, "admin resolves market", status, http.StatusOK, body)

	// Alice is the only winner and takes the whole pool of 400.
	alice.expectBalance(1350)
	bob.expectBalance(750)

	status, body = alice.do(http.MethodPost, "/api/v1/auth/logout", nil)
	expect(t, "logout", status, http.StatusNoContent, body)
	status, body = alice.do(http.MethodGet, "/api/v1/me", nil)
	expect(t, "after logout", status, http.StatusUnauthorized, body)
}

// The free stake is offered until the first bet in a market.
func TestFreeStakeOverHTTP(t *testing.T) {
	t.Parallel()
	c := newTestServer(t, true)
	c.login("boss", true)
	status, body := c.do(http.MethodPost, "/api/v1/admin/markets", map[string]any{
		"kind": "binary", "title": "Will it snow?", "description": "", "closesAt": time.Now().Add(time.Hour),
	})
	expect(t, "create market", status, http.StatusCreated, body)
	if body["freeStake"] != float64(freeStake) {
		t.Fatalf("freeStake before the first bet = %v, want %d", body["freeStake"], freeStake)
	}
	if body["hasBet"] != false {
		t.Fatalf("hasBet before the first bet = %v, want false", body["hasBet"])
	}
	id, _ := body["id"].(float64)
	path := "/api/v1/markets/" + strconv.FormatInt(int64(id), 10)

	status, body = c.do(http.MethodPost, path+"/wagers", map[string]any{"side": "yes", "amount": 20},
		"Idempotency-Key", "11111111-1111-4111-8111-111111111111")
	expect(t, "free bet", status, http.StatusCreated, body)
	c.expectBalance(startingBalance)

	status, body = c.do(http.MethodGet, path, nil)
	expect(t, "get market", status, http.StatusOK, body)
	if body["freeStake"] != 0.0 || body["hasBet"] != true {
		t.Fatalf("after the first bet freeStake = %v, want 0, hasBet = %v, want true", body["freeStake"], body["hasBet"])
	}
	status, body = c.do(http.MethodGet, "/api/v1/markets", nil)
	expect(t, "list markets", status, http.StatusOK, body)
	items, _ := body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("markets: %v", body)
	}
	if item, _ := items[0].(map[string]any); item["freeStake"] != 0.0 {
		t.Fatalf("listed freeStake = %v, want 0", item["freeStake"])
	}
}

// The dev login lets anyone in as anyone, it must not exist unless enabled.
func TestDevLoginDisabled(t *testing.T) {
	t.Parallel()
	c := newTestServer(t, false)
	status, body := c.do(http.MethodPost, "/api/v1/auth/dev/login", map[string]any{"username": "mallory", "admin": true})
	expect(t, "dev login", status, http.StatusNotFound, body)
	status, body = c.do(http.MethodGet, "/api/v1/auth/providers", nil)
	expect(t, "providers", status, http.StatusOK, body)
	if body["devLogin"] != false {
		t.Fatalf("providers: %v", body)
	}
}

// The limit is checked by the request bodies and again by the service, both
// have to agree.
func TestOptionLimitOverHTTP(t *testing.T) {
	t.Parallel()
	c := newTestServer(t, true)
	c.login("admin", true)

	body := func(options int) map[string]any {
		labels := make([]string, options)
		for i := range labels {
			labels[i] = "Answer " + strconv.Itoa(i+1)
		}
		return map[string]any{
			"kind": "choice", "title": "Who wins?", "options": labels,
			"closesAt": time.Now().Add(time.Hour).Format(time.RFC3339),
		}
	}
	status, created := c.do(http.MethodPost, "/api/v1/market-requests", body(2))
	expect(t, "create suggestion", status, http.StatusCreated, created)
	id, ok := created["id"].(float64)
	if !ok {
		t.Fatalf("suggestion without id: %v", created)
	}
	suggestion := "/api/v1/admin/market-requests/" + strconv.FormatInt(int64(id), 10)

	for _, tt := range []struct {
		method, path string
		want         int
	}{
		{http.MethodPost, "/api/v1/admin/markets", http.StatusCreated},
		{http.MethodPost, "/api/v1/market-requests", http.StatusCreated},
		{http.MethodPatch, suggestion, http.StatusOK},
	} {
		name := tt.method + " " + tt.path
		status, got := c.do(tt.method, tt.path, body(25))
		expect(t, name+" with 25 answers", status, tt.want, got)
		status, got = c.do(tt.method, tt.path, body(26))
		if status < 400 || status >= 500 {
			t.Errorf("%s with 26 answers: status %d, want a client error (%v)", name, status, got)
		}
	}
}
