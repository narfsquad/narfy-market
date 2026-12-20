package market

// This file announces opened and resolved markets as ready to post Discord
// messages. They are in German, the language of the server.

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/internal/platform/webhook"
)

// Discord rejects messages above 2000 characters. These limits keep them below
// that, even if every character of the user's text has to be escaped.
const (
	announcedWinners     = 5
	announcedDescription = 300
	announcedOptions     = 400
	announcedNote        = 400
)

// Notifier announces markets through a webhook.
type Notifier struct {
	client    *webhook.Client
	publicURL *url.URL
}

// NewNotifier builds market links from publicURL. It returns nil, which
// announces nothing, when there is no client.
func NewNotifier(client *webhook.Client, publicURL *url.URL) *Notifier {
	if client == nil {
		return nil
	}
	return &Notifier{client: client, publicURL: publicURL}
}

// announceOpened must be called after the market is committed. The market is
// open by then, so a failure is only logged.
func (s *Service) announceOpened(ctx context.Context, market store.Market) {
	if s.cfg.Notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	options, err := s.store.ListOptionPools(ctx, &market.ID)
	if err != nil {
		slog.ErrorContext(ctx, "announce opened market", "market", market.ID, "error", err)
		return
	}
	s.cfg.Notifier.client.Send(ctx, openedMessage(market, options, s.cfg.Notifier.marketURL(market.ID)))
}

// announceResolved must be called after the settlement is committed. The
// payouts are done by then, so a failure is only logged.
func (s *Service) announceResolved(ctx context.Context, market store.Market, refunded bool) {
	if s.cfg.Notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	options, err := s.store.ListOptionPools(ctx, &market.ID)
	if err != nil {
		slog.ErrorContext(ctx, "announce resolved market", "market", market.ID, "error", err)
		return
	}
	winners, err := s.store.ListMarketWinners(ctx, market.ID)
	if err != nil {
		slog.ErrorContext(ctx, "announce resolved market", "market", market.ID, "error", err)
		return
	}
	s.cfg.Notifier.client.Send(ctx,
		resolvedMessage(market, options, winners, refunded, s.cfg.Notifier.marketURL(market.ID)))
}

func (n *Notifier) marketURL(id int64) string {
	return n.publicURL.JoinPath("markets", strconv.FormatInt(id, 10)).String()
}

func openedMessage(m store.Market, options []store.ListOptionPoolsRow, link string) string {
	lines := []string{fmt.Sprintf("🎲 **Neuer Markt: %s**", escape(m.Title))}
	if m.Description != "" {
		lines = append(lines, escape(shorten(m.Description, announcedDescription)))
	}
	switch m.Kind {
	case domain.MarketKindBinary:
		lines = append(lines, "Ja oder nein?")
	case domain.MarketKindNumeric:
		question := "Schätzt die Zahl!"
		if m.Unit != nil && *m.Unit != "" {
			question = fmt.Sprintf("Schätzt die Zahl (%s)!", escape(*m.Unit))
		}
		lines = append(lines, question)
	case domain.MarketKindChoice:
		labels := make([]string, len(options))
		for i, option := range options {
			labels[i] = option.MarketOption.Label
		}
		lines = append(lines, "Antworten: "+escape(shorten(strings.Join(labels, " · "), announcedOptions)))
	}
	// Discord shows <t:…> in the timezone of the reader.
	closesAt := m.ClosesAt.Unix()
	lines = append(lines, fmt.Sprintf("Wetten möglich bis <t:%d:f> (<t:%d:R>)", closesAt, closesAt), link)
	return strings.Join(lines, "\n")
}

func resolvedMessage(
	m store.Market,
	options []store.ListOptionPoolsRow,
	winners []store.ListMarketWinnersRow,
	refunded bool,
	link string,
) string {
	lines := []string{
		fmt.Sprintf("🏁 **Markt aufgelöst: %s**", escape(m.Title)),
		fmt.Sprintf("Ergebnis: **%s**", resolvedAnswer(m, options)),
	}
	if m.ResolutionNote != nil && *m.ResolutionNote != "" {
		lines = append(lines, "> "+escape(shorten(*m.ResolutionNote, announcedNote)))
	}
	switch {
	case refunded:
		lines = append(lines, "Niemand hat gewonnen, alle bekommen ihr Copium zurück.")
	case len(winners) == 0:
		lines = append(lines, "Niemand hat gewettet.")
	default:
		lines = append(lines, "🏆 Gewinner:")
		for _, w := range winners[:min(len(winners), announcedWinners)] {
			guess := ""
			if w.Guess != nil {
				guess = fmt.Sprintf(" (Tipp: %s)", withUnit(*w.Guess, m.Unit))
			}
			lines = append(lines, fmt.Sprintf("- %s bekommt %d Copium%s", mention(w), *w.Payout, guess))
		}
		if more := len(winners) - announcedWinners; more > 0 {
			lines = append(lines, fmt.Sprintf("…und %d weitere", more))
		}
	}
	return strings.Join(append(lines, link), "\n")
}

func resolvedAnswer(m store.Market, options []store.ListOptionPoolsRow) string {
	switch {
	case m.ResolvedOutcome != nil && *m.ResolvedOutcome == domain.BetSideYes:
		return "Ja"
	case m.ResolvedOutcome != nil:
		return "Nein"
	case m.ResolvedValue != nil:
		return withUnit(*m.ResolvedValue, m.Unit)
	case m.ResolvedOptionID != nil:
		for _, option := range options {
			if option.MarketOption.ID == *m.ResolvedOptionID {
				return escape(option.MarketOption.Label)
			}
		}
	}
	return "?"
}

func withUnit(value float64, unit *string) string {
	// 'g' keeps absurdly large guesses short.
	text := strconv.FormatFloat(value, 'f', -1, 64)
	if len(text) > 20 {
		text = strconv.FormatFloat(value, 'g', 6, 64)
	}
	text = strings.Replace(text, ".", ",", 1)
	if unit == nil || *unit == "" {
		return text
	}
	return text + " " + escape(*unit)
}

// mention pings the user on Discord. Dev logins have no Discord account, their
// name is used instead.
func mention(w store.ListMarketWinnersRow) string {
	if strings.Trim(w.DiscordID, "0123456789") != "" {
		return escape(w.DisplayName)
	}
	return "<@" + w.DiscordID + ">"
}

var markdownEscaper = strings.NewReplacer(
	`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "`", "\\`", "|", `\|`,
	">", `\>`, "<", `\<`, "#", `\#`, "[", `\[`, "]", `\]`,
	// A zero width space stops @everyone and @here from pinging.
	"@", "@\u200b",
)

// escape makes text from users safe to post: it stays on one line, cannot
// change the formatting and cannot ping anybody.
func escape(text string) string {
	return markdownEscaper.Replace(strings.Join(strings.Fields(text), " "))
}

func shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}
