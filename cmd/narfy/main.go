// Command narfy runs the narfy-market API server.
//
//	@title				narfy-market API
//	@version			1.0
//	@description		Prediction market for the Narfsquad. Bet Copium on yes/no questions and numeric guesses.
//	@description		Authentication uses an HttpOnly session cookie (`narfy_session`) issued by the Discord login flow.
//	@description		Errors are returned as RFC 9457 problem details.
//	@BasePath			/api/v1
//	@tag.name			markets
//	@tag.description	Browse markets and place bets
//	@tag.name			suggestions
//	@tag.description	Suggest new markets, admins review them
//	@tag.name			me
//	@tag.description	The logged in user
//	@tag.name			admin
//	@tag.description	Review suggestions, resolve and cancel markets
package main

import (
	"log/slog"
	"os"

	"github.com/SoWieMarkus/narfy-market/internal/app"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := app.Run(version); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}
