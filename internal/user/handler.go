package user

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes for logged in users.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/me", h.me)
	r.Get("/me/ledger", h.ledger)
	r.Get("/leaderboard", h.leaderboard)
}

// MountAdmin registers the admin routes.
func (h *Handler) MountAdmin(r chi.Router) {
	r.Post("/users/{userID}/grants", h.grant)
}

// me returns the logged in user including their balance.
//
//	@Summary	Current user
//	@Tags		me
//	@Produce	json
//	@Success	200	{object}	Response
//	@Failure	401	{object}	httpx.Problem
//	@Router		/me [get]
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, toResponse(auth.CurrentUser(r)))
}

// ledger lists the latest balance changes of the user.
//
//	@Summary	My transactions
//	@Tags		me
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]LedgerEntryResponse}
//	@Router		/me/ledger [get]
func (h *Handler) ledger(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.Ledger(r.Context(), auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]LedgerEntryResponse, len(rows))
	for i, row := range rows {
		items[i] = LedgerEntryResponse{
			ID:           row.LedgerEntry.ID,
			Delta:        row.LedgerEntry.Delta,
			Reason:       string(row.LedgerEntry.Reason),
			BalanceAfter: row.LedgerEntry.BalanceAfter,
			MarketID:     row.LedgerEntry.MarketID,
			MarketTitle:  row.MarketTitle,
			CreatedAt:    row.LedgerEntry.CreatedAt,
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[LedgerEntryResponse]{Items: items})
}

// leaderboard ranks users by net worth (balance plus Copium in open markets).
//
//	@Summary	Leaderboard
//	@Tags		users
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]LeaderboardEntryResponse}
//	@Router		/leaderboard [get]
func (h *Handler) leaderboard(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.Leaderboard(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]LeaderboardEntryResponse, len(rows))
	for i, row := range rows {
		items[i] = LeaderboardEntryResponse{
			Rank:        i + 1,
			UserID:      row.ID,
			DisplayName: row.DisplayName,
			AvatarURL:   row.AvatarUrl,
			Balance:     row.Balance,
			AtStake:     row.AtStake,
			NetWorth:    row.Balance + row.AtStake,
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[LeaderboardEntryResponse]{Items: items})
}

// grant gives a user extra Copium.
//
//	@Summary	Grant Copium
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		userID	path		int			true	"user id"
//	@Param		body	body		GrantBody	true	"amount"
//	@Success	200		{object}	GrantResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Router		/admin/users/{userID}/grants [post]
func (h *Handler) grant(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "userID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[GrantBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	balance, err := h.service.Grant(r.Context(), id, body.Amount)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, GrantResponse{Balance: balance})
}
