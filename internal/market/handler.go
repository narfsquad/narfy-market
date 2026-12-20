package market

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/SoWieMarkus/gokit/apperr"
	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/domain"
)

type Handler struct {
	service *Service
	now     func() time.Time
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service, now: time.Now}
}

// Mount registers the routes for logged in users.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/me/positions", h.myPositions)
	r.Get("/markets", h.listMarkets)
	r.Route("/markets/{marketID}", func(r chi.Router) {
		r.Get("/", h.getMarket)
		r.Get("/history", h.marketHistory)
		r.Get("/positions", h.marketPositions)
		r.Get("/wagers", h.marketWagers)
		r.Post("/wagers", h.placeWager)
	})
	r.Post("/market-requests", h.createSuggestion)
	r.Get("/me/market-requests", h.mySuggestions)
}

// MountAdmin registers the admin routes.
func (h *Handler) MountAdmin(r chi.Router) {
	r.Post("/markets", h.createMarket)
	r.Patch("/markets/{marketID}", h.updateMarket)
	r.Post("/markets/{marketID}/resolve", h.resolveMarket)
	r.Post("/markets/{marketID}/cancel", h.cancelMarket)
	r.Get("/market-requests", h.listSuggestions)
	r.Patch("/market-requests/{requestID}", h.updateSuggestion)
	r.Post("/market-requests/{requestID}/approve", h.approveSuggestion)
	r.Post("/market-requests/{requestID}/reject", h.rejectSuggestion)
}

// listMarkets returns all markets with their pool statistics.
//
//	@Summary	List markets
//	@Tags		markets
//	@Produce	json
//	@Param		status	query		string	false	"filter by stored status"	Enums(open, resolved, cancelled)
//	@Success	200		{object}	httpx.ListDoc{items=[]Response}
//	@Failure	400		{object}	httpx.Problem
//	@Failure	401		{object}	httpx.Problem
//	@Router		/markets [get]
func (h *Handler) listMarkets(w http.ResponseWriter, r *http.Request) {
	var status *domain.MarketStatus
	if raw := r.URL.Query().Get("status"); raw != "" {
		s := domain.MarketStatus(raw)
		status = &s
	}
	if status != nil && !status.Valid() {
		httpx.Error(w, r, apperr.Invalid("invalid_status", "status must be open, resolved or cancelled"))
		return
	}

	rows, err := h.service.List(r.Context(), status, auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	options, err := h.service.OptionPools(r.Context(), nil)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	now := h.now()
	items := make([]Response, len(rows))
	for i, row := range rows {
		free := h.service.FreeStake(row.ViewerStake > 0)
		items[i] = ToResponse(row.Market, toCreator(row.Market.CreatedBy, row.CreatorName, row.CreatorAvatarUrl), row.TotalPool, row.YesPool, row.Participants, free, row.ViewerStake, options[row.Market.ID], now)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[Response]{Items: items})
}

// getMarket returns a single market.
//
//	@Summary	Get a market
//	@Tags		markets
//	@Produce	json
//	@Param		marketID	path		int	true	"market id"
//	@Success	200			{object}	Response
//	@Failure	404			{object}	httpx.Problem
//	@Router		/markets/{marketID} [get]
func (h *Handler) getMarket(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondMarket(w, r, id, http.StatusOK)
}

// marketHistory returns how the implied probability evolved with every bet.
//
//	@Summary	Probability history
//	@Tags		markets
//	@Produce	json
//	@Param		marketID	path		int	true	"market id"
//	@Success	200			{object}	httpx.ListDoc{items=[]HistoryPointResponse}
//	@Router		/markets/{marketID}/history [get]
func (h *Handler) marketHistory(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	rows, err := h.service.History(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]HistoryPointResponse, len(rows))
	optionPools := map[int64]int64{}
	for i, row := range rows {
		items[i] = HistoryPointResponse{
			Time:           row.CreatedAt,
			YesProbability: float64(row.YesPool) / float64(row.TotalPool),
			TotalPool:      row.TotalPool,
		}
		if row.OptionID == nil {
			continue
		}
		optionPools[*row.OptionID] += row.Amount
		items[i].Options = make(map[int64]float64, len(optionPools))
		for option, pool := range optionPools {
			items[i].Options[option] = float64(pool) / float64(row.TotalPool)
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[HistoryPointResponse]{Items: items})
}

// marketPositions lists everybody's stake in a market. Until the market is
// resolved, other users' positions are anonymous: userId and displayName are
// null.
//
//	@Summary	Positions in a market
//	@Tags		markets
//	@Produce	json
//	@Param		marketID	path		int	true	"market id"
//	@Success	200			{object}	httpx.ListDoc{items=[]PositionResponse}
//	@Failure	404			{object}	httpx.Problem
//	@Router		/markets/{marketID}/positions [get]
func (h *Handler) marketPositions(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	rows, err := h.service.Positions(r.Context(), id, auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]PositionResponse, len(rows))
	for i, row := range rows {
		items[i] = PositionResponse{
			AvatarURL:   row.AvatarUrl,
			Side:        (*string)(row.Position.Side),
			Guess:       row.Position.Guess,
			OptionID:    row.Position.OptionID,
			OptionLabel: row.OptionLabel,
			Stake:       row.Position.Stake,
			FreeStake:   row.Position.FreeStake,
			Payout:      row.Position.Payout,
		}
		if row.Position.UserID != 0 {
			items[i].UserID = &row.Position.UserID
			items[i].DisplayName = &row.DisplayName
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[PositionResponse]{Items: items})
}

// marketWagers lists the most recent bets of a market. Until the market is
// resolved only the caller's own bets are listed.
//
//	@Summary	Recent bets
//	@Tags		markets
//	@Produce	json
//	@Param		marketID	path		int	true	"market id"
//	@Success	200			{object}	httpx.ListDoc{items=[]WagerResponse}
//	@Failure	404			{object}	httpx.Problem
//	@Router		/markets/{marketID}/wagers [get]
func (h *Handler) marketWagers(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	rows, err := h.service.RecentWagers(r.Context(), id, auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]WagerResponse, len(rows))
	for i, row := range rows {
		items[i] = WagerResponse{
			ID:          row.ID,
			UserID:      row.UserID,
			DisplayName: row.DisplayName,
			AvatarURL:   row.AvatarUrl,
			Side:        (*string)(row.Side),
			Guess:       row.Guess,
			OptionID:    row.OptionID,
			OptionLabel: row.OptionLabel,
			Amount:      row.Amount,
			CreatedAt:   row.CreatedAt,
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[WagerResponse]{Items: items})
}

// placeWager puts Copium on an outcome. Bets can be topped up but never
// withdrawn. The house pays the free stake of the market towards the first bet
// of every user. Send a fresh UUID as Idempotency-Key per bet; retries with the
// same key are answered without booking the bet twice.
//
//	@Summary	Place a bet
//	@Tags		markets
//	@Accept		json
//	@Produce	json
//	@Param		marketID		path		int				true	"market id"
//	@Param		Idempotency-Key	header		string			true	"UUID unique per bet"
//	@Param		body			body		PlaceWagerBody	true	"the bet"
//	@Success	201				{object}	PlaceWagerResponse
//	@Success	200				{object}	PlaceWagerResponse	"replayed request"
//	@Failure	400				{object}	httpx.Problem
//	@Failure	404				{object}	httpx.Problem
//	@Failure	409				{object}	httpx.Problem
//	@Failure	422				{object}	httpx.Problem
//	@Router		/markets/{marketID}/wagers [post]
func (h *Handler) placeWager(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	key, err := uuid.Parse(r.Header.Get("Idempotency-Key"))
	if err != nil {
		httpx.Error(w, r, apperr.Invalid("idempotency_key_required", "Idempotency-Key header must be a UUID"))
		return
	}
	body, err := httpx.Decode[PlaceWagerBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	result, err := h.service.PlaceWager(r.Context(), PlaceWagerInput{
		MarketID:       id,
		UserID:         auth.CurrentUser(r).ID,
		Side:           (*domain.BetSide)(body.Side),
		Guess:          body.Guess,
		OptionID:       body.OptionID,
		Amount:         body.Amount,
		IdempotencyKey: key,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	status := http.StatusCreated
	if result.Replayed {
		status = http.StatusOK
	}
	httpx.JSON(w, status, PlaceWagerResponse{WagerID: result.Wager.ID, Balance: result.Balance, Replayed: result.Replayed})
}

// myPositions lists every market the logged in user has a stake in.
//
//	@Summary	My positions
//	@Tags		me
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]PortfolioPositionResponse}
//	@Router		/me/positions [get]
func (h *Handler) myPositions(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.UserPositions(r.Context(), auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	now := h.now()
	items := make([]PortfolioPositionResponse, len(rows))
	for i, row := range rows {
		items[i] = PortfolioPositionResponse{
			MarketID:         row.Position.MarketID,
			MarketTitle:      row.Title,
			MarketKind:       string(row.Kind),
			MarketStatus:     PublicStatus(row.Status, row.ClosesAt, now),
			ClosesAt:         row.ClosesAt,
			Unit:             row.Unit,
			Side:             (*string)(row.Position.Side),
			Guess:            row.Position.Guess,
			OptionID:         row.Position.OptionID,
			OptionLabel:      row.OptionLabel,
			Stake:            row.Position.Stake,
			FreeStake:        row.Position.FreeStake,
			Payout:           row.Position.Payout,
			ResolvedOutcome:  (*string)(row.ResolvedOutcome),
			ResolvedValue:    row.ResolvedValue,
			ResolvedOptionID: row.ResolvedOptionID,
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[PortfolioPositionResponse]{Items: items})
}

// createMarket opens a new market directly, skipping the request queue.
//
//	@Summary	Create a market
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		body	body		CreateBody	true	"market"
//	@Success	201		{object}	Response
//	@Failure	400		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Router		/admin/markets [post]
func (h *Handler) createMarket(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[CreateBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	market, err := h.service.Create(r.Context(), auth.CurrentUser(r).ID, Draft{
		Kind:        domain.MarketKind(body.Kind),
		Title:       body.Title,
		Description: body.Description,
		Unit:        body.Unit,
		Tolerance:   body.Tolerance,
		Options:     body.Options,
		Tags:        body.Tags,
		ClosesAt:    body.ClosesAt,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondMarket(w, r, market.ID, http.StatusCreated)
}

// updateMarket edits an open market. Settled markets are immutable.
//
//	@Summary	Edit a market
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		marketID	path		int			true	"market id"
//	@Param		body		body		UpdateBody	true	"fields to change"
//	@Success	200			{object}	Response
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/markets/{marketID} [patch]
func (h *Handler) updateMarket(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[UpdateBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if _, err := h.service.Update(r.Context(), id, Patch(body)); err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondMarket(w, r, id, http.StatusOK)
}

// resolveMarket settles a market and pays out the pool ("auflösen").
//
//	@Summary		Resolve a market
//	@Description	Binary markets need an outcome, numeric markets a value. Payouts are booked atomically.
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			marketID	path		int			true	"market id"
//	@Param			body		body		ResolveBody	true	"result"
//	@Success		200			{object}	Response
//	@Failure		400			{object}	httpx.Problem
//	@Failure		404			{object}	httpx.Problem
//	@Failure		409			{object}	httpx.Problem
//	@Router			/admin/markets/{marketID}/resolve [post]
func (h *Handler) resolveMarket(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[ResolveBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	_, err = h.service.Resolve(r.Context(), id, Resolution{
		Outcome:  (*domain.BetSide)(body.Outcome),
		Value:    body.Value,
		OptionID: body.OptionID,
		Note:     body.Note,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondMarket(w, r, id, http.StatusOK)
}

// cancelMarket voids a market and refunds all stakes except the free ones.
//
//	@Summary	Cancel a market
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		marketID	path		int			true	"market id"
//	@Param		body		body		CancelBody	true	"reason"
//	@Success	200			{object}	Response
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/markets/{marketID}/cancel [post]
func (h *Handler) cancelMarket(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "marketID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[CancelBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if _, err := h.service.Cancel(r.Context(), id, body.Note); err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondMarket(w, r, id, http.StatusOK)
}

// respondMarket writes the current state of a market including its pools.
func (h *Handler) respondMarket(w http.ResponseWriter, r *http.Request, id int64, status int) {
	row, err := h.service.Get(r.Context(), id, auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	options, err := h.service.OptionPools(r.Context(), &id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	free := h.service.FreeStake(row.ViewerStake > 0)
	httpx.JSON(w, status, ToResponse(row.Market, toCreator(row.Market.CreatedBy, row.CreatorName, row.CreatorAvatarUrl), row.TotalPool, row.YesPool, row.Participants, free, row.ViewerStake, options[id], h.now()))
}
