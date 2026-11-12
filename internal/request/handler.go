package request

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/httpx"
	"github.com/SoWieMarkus/narfy-market/internal/market"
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
	r.Post("/market-requests", h.createMarketRequest)
	r.Get("/me/market-requests", h.myMarketRequests)
}

// MountAdmin registers the review routes.
func (h *Handler) MountAdmin(r chi.Router) {
	r.Get("/market-requests", h.listMarketRequests)
	r.Patch("/market-requests/{requestID}", h.updateMarketRequest)
	r.Post("/market-requests/{requestID}/approve", h.approveMarketRequest)
	r.Post("/market-requests/{requestID}/reject", h.rejectMarketRequest)
}

// createMarketRequest lets any user suggest a new market.
//
//	@Summary	Suggest a market
//	@Tags		market-requests
//	@Accept		json
//	@Produce	json
//	@Param		body	body		CreateBody	true	"suggestion"
//	@Success	201		{object}	Response
//	@Failure	400		{object}	httpx.Problem
//	@Router		/market-requests [post]
func (h *Handler) createMarketRequest(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[CreateBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	user := auth.CurrentUser(r)
	request, err := h.service.Create(r.Context(), user.ID, Draft{
		Kind:        domain.MarketKind(body.Kind),
		Title:       body.Title,
		Description: body.Description,
		Unit:        body.Unit,
		Tolerance:   body.Tolerance,
		ClosesAt:    body.ClosesAt,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toResponse(request, user.DisplayName))
}

// myMarketRequests lists the suggestions of the current user.
//
//	@Summary	My suggestions
//	@Tags		me
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]Response}
//	@Router		/me/market-requests [get]
func (h *Handler) myMarketRequests(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.ListMine(r.Context(), auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]Response, len(rows))
	for i, row := range rows {
		items[i] = toResponse(row.MarketRequest, row.RequesterName)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[Response]{Items: items})
}

// listMarketRequests is the admin review queue.
//
//	@Summary	List suggestions
//	@Tags		admin
//	@Produce	json
//	@Param		status	query		string	false	"filter by status"	Enums(pending, approved, rejected)
//	@Success	200		{object}	httpx.ListDoc{items=[]Response}
//	@Failure	403		{object}	httpx.Problem
//	@Router		/admin/market-requests [get]
func (h *Handler) listMarketRequests(w http.ResponseWriter, r *http.Request) {
	var status *domain.RequestStatus
	if raw := r.URL.Query().Get("status"); raw != "" {
		s := domain.RequestStatus(raw)
		status = &s
	}
	if status != nil && !status.Valid() {
		httpx.Error(w, r, domain.Invalid("invalid_status", "status must be pending, approved or rejected"))
		return
	}
	rows, err := h.service.List(r.Context(), status)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]Response, len(rows))
	for i, row := range rows {
		items[i] = toResponse(row.MarketRequest, row.RequesterName)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[Response]{Items: items})
}

// updateMarketRequest lets admins polish a suggestion before approving it.
//
//	@Summary	Edit a suggestion
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		requestID	path		int			true	"request id"
//	@Param		body		body		UpdateBody	true	"fields to change"
//	@Success	200			{object}	Response
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/market-requests/{requestID} [patch]
func (h *Handler) updateMarketRequest(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "requestID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[UpdateBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	request, err := h.service.Update(r.Context(), id, Patch{
		Kind:        (*domain.MarketKind)(body.Kind),
		Title:       body.Title,
		Description: body.Description,
		Unit:        body.Unit,
		Tolerance:   body.Tolerance,
		ClosesAt:    body.ClosesAt,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(request, ""))
}

// approveMarketRequest turns a suggestion into a live market.
//
//	@Summary	Approve a suggestion
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		requestID	path		int			true	"request id"
//	@Param		body		body		ApproveBody	true	"overrides"
//	@Success	201			{object}	market.Response
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/market-requests/{requestID}/approve [post]
func (h *Handler) approveMarketRequest(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "requestID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[ApproveBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	created, err := h.service.Approve(r.Context(), id, auth.CurrentUser(r).ID, body.ClosesAt, body.Note)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, market.ToResponse(created, 0, 0, 0, h.now()))
}

// rejectMarketRequest declines a suggestion.
//
//	@Summary	Reject a suggestion
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		requestID	path		int			true	"request id"
//	@Param		body		body		RejectBody	true	"reason"
//	@Success	200			{object}	Response
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/market-requests/{requestID}/reject [post]
func (h *Handler) rejectMarketRequest(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "requestID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[RejectBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	request, err := h.service.Reject(r.Context(), id, auth.CurrentUser(r).ID, body.Note)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toResponse(request, ""))
}
