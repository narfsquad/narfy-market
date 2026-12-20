package market_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/internal/platform/webhook"
)

// setupWebhook is setup with a receiver for the announcements.
func setupWebhook(t *testing.T) (e env, next func() string) {
	t.Helper()
	received := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var body struct{ Text string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode announcement: %v", err)
		}
		received <- body.Text
	}))
	t.Cleanup(srv.Close)

	e = setup(t)
	client := webhook.New(webhook.Config{URL: srv.URL, TokenHeader: "X-Bot-Key", Token: "secret"})
	publicURL := &url.URL{Scheme: "https", Host: "market.example"}
	e.markets = market.NewService(e.store, metrics.New("test", nil), market.Config{
		Notifier: market.NewNotifier(client, publicURL),
	})
	next = func() string {
		t.Helper()
		select {
		case text := <-received:
			return text
		case <-time.After(5 * time.Second):
			t.Fatal("no announcement received")
			return ""
		}
	}
	return e, next
}

func expectText(t *testing.T, got string, want ...string) {
	t.Helper()
	if text := strings.Join(want, "\n"); got != text {
		t.Fatalf("announcement:\n%s\n\nwant:\n%s", got, text)
	}
}

func TestAnnounceChoiceMarket(t *testing.T) {
	e, next := setupWebhook(t)
	ctx := context.Background()
	bob, err := e.store.CreateUser(ctx, store.CreateUserParams{DiscordID: "123456", Username: "bob", DisplayName: "bob"})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if _, err := e.store.CreditUser(ctx, store.CreditUserParams{ID: bob.ID, Amount: 100}); err != nil {
		t.Fatalf("credit: %v", err)
	}

	m, err := e.markets.Create(ctx, e.admin.ID, market.Draft{
		Kind: domain.MarketKindChoice, Title: "Who *wins*? @everyone", Description: "The\nfinal",
		Options: []string{"Red", "Blue"}, ClosesAt: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	const title, link = "Who \\*wins\\*? @\u200beveryone", "https://market.example/markets/1"
	expectText(t, next(),
		"🎲 **Neuer Markt: "+title+"**",
		"The final",
		"Antworten: Red · Blue",
		"Wetten möglich bis <t:4102444800:f> (<t:4102444800:R>)",
		link)

	options, err := e.markets.OptionPools(ctx, &m.ID)
	if err != nil {
		t.Fatalf("options: %v", err)
	}
	red, blue := options[m.ID][0].MarketOption.ID, options[m.ID][1].MarketOption.ID
	for user, option := range map[int64]int64{e.user("alice").ID: red, bob.ID: blue} {
		_, err := e.markets.PlaceWager(ctx, market.PlaceWagerInput{
			MarketID: m.ID, UserID: user, OptionID: &option, Amount: 100, IdempotencyKey: uuid.New(),
		})
		if err != nil {
			t.Fatalf("bet: %v", err)
		}
	}
	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{OptionID: &blue, Note: ptr("3:1")}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	expectText(t, next(),
		"🏁 **Markt aufgelöst: "+title+"**",
		"Ergebnis: **Blue**",
		"> 3:1",
		"🏆 Gewinner:",
		"- <@123456> bekommt 200 Copium",
		link)
}

func TestAnnounceResults(t *testing.T) {
	yes, no := ptr(domain.BetSideYes), ptr(domain.BetSideNo)
	tests := []struct {
		name       string
		kind       domain.MarketKind
		tolerance  *float64
		side       *domain.BetSide
		guess      *float64
		bettors    []string
		resolution market.Resolution
		want       []string
	}{
		{
			name: "nobody won", kind: domain.MarketKindBinary, side: no, bettors: []string{"a"},
			resolution: market.Resolution{Outcome: yes},
			want:       []string{"Ergebnis: **Ja**", "Niemand hat gewonnen, alle bekommen ihr Copium zurück."},
		},
		{
			name: "no bets", kind: domain.MarketKindBinary,
			resolution: market.Resolution{Outcome: no},
			want:       []string{"Ergebnis: **Nein**", "Niemand hat gewettet."},
		},
		{
			name: "more winners than listed", kind: domain.MarketKindNumeric, tolerance: ptr(1.0), guess: ptr(42.5),
			bettors:    []string{"a", "b", "c", "d", "e", "f", "g"},
			resolution: market.Resolution{Value: ptr(42.5)},
			want: []string{
				"Ergebnis: **42,5**",
				"🏆 Gewinner:",
				"- a bekommt 100 Copium (Tipp: 42,5)",
				"- b bekommt 100 Copium (Tipp: 42,5)",
				"- c bekommt 100 Copium (Tipp: 42,5)",
				"- d bekommt 100 Copium (Tipp: 42,5)",
				"- e bekommt 100 Copium (Tipp: 42,5)",
				"…und 2 weitere",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, next := setupWebhook(t)
			m := e.market(tt.kind, tt.tolerance)
			next() // opened
			for _, name := range tt.bettors {
				if err := e.bet(m.ID, e.user(name).ID, tt.side, tt.guess, 100); err != nil {
					t.Fatalf("bet: %v", err)
				}
			}
			if _, err := e.markets.Resolve(context.Background(), m.ID, tt.resolution); err != nil {
				t.Fatalf("resolve: %v", err)
			}
			want := append([]string{"🏁 **Markt aufgelöst: Will it happen?**"}, tt.want...)
			expectText(t, next(), append(want, "https://market.example/markets/1")...)
		})
	}
}

func TestAnnounceApprovedSuggestion(t *testing.T) {
	e, next := setupWebhook(t)
	ctx := context.Background()
	closesAt := time.Now().Add(time.Hour)
	suggestion, err := e.markets.Suggest(ctx, e.user("alice").ID, market.SuggestionDraft{
		Kind: domain.MarketKindBinary, Title: "Will it snow?", ClosesAt: &closesAt,
	})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	if _, err := e.markets.ApproveSuggestion(ctx, suggestion.ID, e.admin.ID, nil, nil); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if text := next(); !strings.HasPrefix(text, "🎲 **Neuer Markt: Will it snow?**\nJa oder nein?\n") {
		t.Fatalf("unexpected announcement: %s", text)
	}
}

func TestAnnouncementsFitIntoDiscordMessages(t *testing.T) {
	e, next := setupWebhook(t)
	ctx := context.Background()
	options := make([]string, 25)
	for i := range options {
		options[i] = strings.Repeat("*", 70) + string(rune('a'+i))
	}
	m, err := e.markets.Create(ctx, e.admin.ID, market.Draft{
		Kind: domain.MarketKindChoice, Title: strings.Repeat("*", 140), Description: strings.Repeat("*", 5000),
		Options: options, ClosesAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	pools, err := e.markets.OptionPools(ctx, &m.ID)
	if err != nil {
		t.Fatalf("options: %v", err)
	}
	opened := next()
	winner := pools[m.ID][0].MarketOption.ID
	_, err = e.markets.Resolve(ctx, m.ID, market.Resolution{OptionID: &winner, Note: ptr(strings.Repeat("*", 1000))})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	for _, text := range []string{opened, next()} {
		if n := len(utf16.Encode([]rune(text))); n > 2000 {
			t.Errorf("message has %d characters, Discord allows 2000", n)
		}
	}
}
