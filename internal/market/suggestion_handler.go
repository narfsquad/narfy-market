package market

import (
	"net/http"
	"time"

	"github.com/SoWieMarkus/gokit/apperr"
	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

type NewSuggestionBody struct {
	Kind        string   `json:"kind"                validate:"required,oneof=binary numeric choice" enums:"binary,numeric,choice"`
	Title       string   `json:"title"               validate:"required,min=3,max=140"`
	Description string   `json:"description"         validate:"max=5000"`
	Unit        *string  `json:"unit,omitempty"      validate:"omitempty,max=16"`
	Tolerance   *float64 `json:"tolerance,omitempty" validate:"omitempty,gt=0"`
	// Options are the answers of a choice market (2 to 25).
	Options []string `json:"options,omitempty"  validate:"omitempty,max=25,dive,max=80"`
	// Tags are up to 5 labels, stored in lower case.
	Tags     []string   `json:"tags,omitempty" validate:"omitempty,max=5,dive,max=24"`
	ClosesAt *time.Time `json:"closesAt,omitempty"`
}

type UpdateSuggestionBody struct {
	Kind        *string  `json:"kind,omitempty"        validate:"omitempty,oneof=binary numeric choice" enums:"binary,numeric,choice"`
	Title       *string  `json:"title,omitempty"       validate:"omitempty,min=3,max=140"`
	Description *string  `json:"description,omitempty" validate:"omitempty,max=5000"`
	Unit        *string  `json:"unit,omitempty"        validate:"omitempty,max=16"`
	Tolerance   *float64 `json:"tolerance,omitempty"   validate:"omitempty,gt=0"`
	// Options replaces all answers of a choice suggestion.
	Options []string `json:"options,omitempty"   validate:"omitempty,max=25,dive,max=80"`
	// Tags replaces all tags, an empty list removes them.
	Tags     []string   `json:"tags,omitempty" validate:"omitempty,max=5,dive,max=24"`
	ClosesAt *time.Time `json:"closesAt,omitempty"`
}

type ApproveSuggestionBody struct {
	// ClosesAt overrides the closing time suggested by the requester.
	ClosesAt *time.Time `json:"closesAt,omitempty"`
	Note     *string    `json:"note,omitempty"     validate:"omitempty,max=1000"`
}

type RejectSuggestionBody struct {
	Note *string `json:"note,omitempty" validate:"omitempty,max=1000"`
}

type SuggestionResponse struct {
	ID            int64      `json:"id"`
	Kind          string     `json:"kind"   enums:"binary,numeric,choice"`
	Status        string     `json:"status" enums:"pending,approved,rejected"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Unit          *string    `json:"unit"`
	Tolerance     *float64   `json:"tolerance"`
	Options       []string   `json:"options"`
	Tags          []string   `json:"tags"`
	ClosesAt      *time.Time `json:"closesAt"`
	RequestedBy   int64      `json:"requestedBy"`
	RequesterName string     `json:"requesterName"`
	ReviewNote    *string    `json:"reviewNote"`
	ReviewedAt    *time.Time `json:"reviewedAt"`
	MarketID      *int64     `json:"marketId"`
	CreatedAt     time.Time  `json:"createdAt"`
}

func toSuggestionResponse(r store.MarketRequest, requesterName string) SuggestionResponse {
	return SuggestionResponse{
		ID:            r.ID,
		Kind:          string(r.Kind),
		Status:        string(r.Status),
		Title:         r.Title,
		Description:   r.Description,
		Unit:          r.Unit,
		Tolerance:     r.Tolerance,
		Options:       DecodeOptions(r.Options),
		Tags:          DecodeTags(r.Tags),
		ClosesAt:      r.ClosesAt,
		RequestedBy:   r.RequestedBy,
		RequesterName: requesterName,
		ReviewNote:    r.ReviewNote,
		ReviewedAt:    r.ReviewedAt,
		MarketID:      r.MarketID,
		CreatedAt:     r.CreatedAt,
	}
}

// createSuggestion lets any user suggest a new market.
//
//	@Summary	Suggest a market
//	@Tags		suggestions
//	@Accept		json
//	@Produce	json
//	@Param		body	body		NewSuggestionBody	true	"suggestion"
//	@Success	201		{object}	SuggestionResponse
//	@Failure	400		{object}	httpx.Problem
//	@Router		/market-requests [post]
func (h *Handler) createSuggestion(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[NewSuggestionBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	user := auth.CurrentUser(r)
	request, err := h.service.Suggest(r.Context(), user.ID, SuggestionDraft{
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
	httpx.JSON(w, http.StatusCreated, toSuggestionResponse(request, user.DisplayName))
}

// mySuggestions lists the suggestions of the current user.
//
//	@Summary	My suggestions
//	@Tags		me
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]SuggestionResponse}
//	@Router		/me/market-requests [get]
func (h *Handler) mySuggestions(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.MySuggestions(r.Context(), auth.CurrentUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]SuggestionResponse, len(rows))
	for i, row := range rows {
		items[i] = toSuggestionResponse(row.MarketRequest, row.RequesterName)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[SuggestionResponse]{Items: items})
}

// listSuggestions is the admin review queue.
//
//	@Summary	List suggestions
//	@Tags		admin
//	@Produce	json
//	@Param		status	query		string	false	"filter by status"	Enums(pending, approved, rejected)
//	@Success	200		{object}	httpx.ListDoc{items=[]SuggestionResponse}
//	@Failure	403		{object}	httpx.Problem
//	@Router		/admin/market-requests [get]
func (h *Handler) listSuggestions(w http.ResponseWriter, r *http.Request) {
	var status *domain.RequestStatus
	if raw := r.URL.Query().Get("status"); raw != "" {
		s := domain.RequestStatus(raw)
		status = &s
	}
	if status != nil && !status.Valid() {
		httpx.Error(w, r, apperr.Invalid("invalid_status", "status must be pending, approved or rejected"))
		return
	}
	rows, err := h.service.Suggestions(r.Context(), status)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]SuggestionResponse, len(rows))
	for i, row := range rows {
		items[i] = toSuggestionResponse(row.MarketRequest, row.RequesterName)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[SuggestionResponse]{Items: items})
}

// updateSuggestion lets admins polish a suggestion before approving it.
//
//	@Summary	Edit a suggestion
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		requestID	path		int						true	"request id"
//	@Param		body		body		UpdateSuggestionBody	true	"fields to change"
//	@Success	200			{object}	SuggestionResponse
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/market-requests/{requestID} [patch]
func (h *Handler) updateSuggestion(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "requestID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[UpdateSuggestionBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	request, err := h.service.UpdateSuggestion(r.Context(), id, SuggestionPatch{
		Kind:        (*domain.MarketKind)(body.Kind),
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
	httpx.JSON(w, http.StatusOK, toSuggestionResponse(request, ""))
}

// approveSuggestion turns a suggestion into a live market.
//
//	@Summary	Approve a suggestion
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		requestID	path		int						true	"request id"
//	@Param		body		body		ApproveSuggestionBody	true	"overrides"
//	@Success	201			{object}	Response
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/market-requests/{requestID}/approve [post]
func (h *Handler) approveSuggestion(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "requestID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[ApproveSuggestionBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	created, err := h.service.ApproveSuggestion(r.Context(), id, auth.CurrentUser(r).ID, body.ClosesAt, body.Note)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondMarket(w, r, created.ID, http.StatusCreated)
}

// rejectSuggestion declines a suggestion.
//
//	@Summary	Reject a suggestion
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Param		requestID	path		int						true	"request id"
//	@Param		body		body		RejectSuggestionBody	true	"reason"
//	@Success	200			{object}	SuggestionResponse
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem
//	@Router		/admin/market-requests/{requestID}/reject [post]
func (h *Handler) rejectSuggestion(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "requestID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[RejectSuggestionBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	request, err := h.service.RejectSuggestion(r.Context(), id, auth.CurrentUser(r).ID, body.Note)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toSuggestionResponse(request, ""))
}
