package user

import (
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

type Response struct {
	ID          int64   `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
	IsAdmin     bool    `json:"isAdmin"`
	Balance     int64   `json:"balance"`
}

type LedgerEntryResponse struct {
	ID           int64     `json:"id"`
	Delta        int64     `json:"delta"`
	Reason       string    `json:"reason" enums:"signup_bonus,wager,payout,refund,admin_grant"`
	BalanceAfter int64     `json:"balanceAfter"`
	MarketID     *int64    `json:"marketId"`
	MarketTitle  *string   `json:"marketTitle"`
	CreatedAt    time.Time `json:"createdAt"`
}

type LeaderboardEntryResponse struct {
	Rank        int     `json:"rank"`
	UserID      int64   `json:"userId"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
	Balance     int64   `json:"balance"`
	AtStake     int64   `json:"atStake"`
	NetWorth    int64   `json:"netWorth"`
}

type GrantBody struct {
	Amount int64 `json:"amount" validate:"required,gt=0,lte=1000000" example:"500"`
}

type GrantResponse struct {
	Balance int64 `json:"balance"`
}

func toResponse(u store.User) Response {
	return Response{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarUrl,
		IsAdmin:     u.IsAdmin,
		Balance:     u.Balance,
	}
}
