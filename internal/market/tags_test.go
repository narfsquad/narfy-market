package market_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
)

func wantTags(t *testing.T, raw string, want ...string) {
	t.Helper()
	if got := market.DecodeTags(raw); !slices.Equal(got, want) {
		t.Fatalf("tags = %q, want %q", got, want)
	}
}

func taggedDraft(tags ...string) market.Draft {
	return market.Draft{
		Kind: domain.MarketKindBinary, Title: "Will it happen?", Tags: tags, ClosesAt: time.Now().Add(time.Hour),
	}
}

func TestTagsAreNormalizedAndEditable(t *testing.T) {
	e := setup(t)
	ctx := context.Background()

	created, err := e.markets.Create(ctx, e.admin.ID, taggedDraft(" #Gaming ", "gaming", "LAN  Party"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	wantTags(t, created.Tags, "gaming", "lan party")

	updated, err := e.markets.Update(ctx, created.ID, market.Patch{Title: ptr("New title")})
	if err != nil {
		t.Fatalf("update title: %v", err)
	}
	wantTags(t, updated.Tags, "gaming", "lan party")

	updated, err = e.markets.Update(ctx, created.ID, market.Patch{Tags: []string{}})
	if err != nil {
		t.Fatalf("clear tags: %v", err)
	}
	wantTags(t, updated.Tags)
}

func TestInvalidTagsAreRejected(t *testing.T) {
	e := setup(t)
	for name, tags := range map[string][]string{
		"empty":    {"#"},
		"too long": {strings.Repeat("x", 25)},
		"too many": {"a", "b", "c", "d", "e", "f"},
	} {
		if _, err := e.markets.Create(context.Background(), e.admin.ID, taggedDraft(tags...)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestApprovedSuggestionKeepsTags(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	closesAt := time.Now().Add(time.Hour)

	suggestion, err := e.markets.Suggest(ctx, e.user("alice").ID, market.SuggestionDraft{
		Kind: domain.MarketKindBinary, Title: "Will it happen?", Tags: []string{"Politics"}, ClosesAt: &closesAt,
	})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	wantTags(t, suggestion.Tags, "politics")

	suggestion, err = e.markets.UpdateSuggestion(ctx, suggestion.ID, market.SuggestionPatch{Tags: []string{"sports"}})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	wantTags(t, suggestion.Tags, "sports")

	created, err := e.markets.ApproveSuggestion(ctx, suggestion.ID, e.admin.ID, nil, nil)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	wantTags(t, created.Tags, "sports")
}
