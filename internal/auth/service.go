package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/discord"
	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/store"
)

// Session is an issued login. Token is only ever shown to the client, the
// database stores its hash.
type Session struct {
	Token     string
	ExpiresAt time.Time
}

// Config tunes sign-up and sessions.
type Config struct {
	AdminDiscordIDs []string
	StartingBalance int64
	SessionTTL      time.Duration
}

// Service handles login, sign-up and sessions.
type Service struct {
	store   *store.Store
	discord *discord.Client
	metrics *metrics.Metrics
	cfg     Config
}

func NewService(st *store.Store, discordClient *discord.Client, m *metrics.Metrics, cfg Config) *Service {
	return &Service{store: st, discord: discordClient, metrics: m, cfg: cfg}
}

// NewState creates an unguessable value for the OAuth state parameter.
func (s *Service) NewState() string {
	return rand.Text()
}

func (s *Service) DiscordLoginURL(state string) string {
	return s.discord.AuthCodeURL(state)
}

// LoginWithDiscord finishes the OAuth flow, creates the user on first login
// and issues a session.
func (s *Service) LoginWithDiscord(ctx context.Context, code string) (Session, error) {
	profile, err := s.discord.Exchange(ctx, code)
	if errors.Is(err, discord.ErrNotMember) {
		return Session{}, domain.ErrNotGuildMember
	}
	if err != nil {
		return Session{}, fmt.Errorf("discord login: %w", err)
	}
	user, err := s.upsertUser(ctx, profile.ID, store.UpdateUserProfileParams{
		Username:    profile.Username,
		DisplayName: profile.DisplayName(),
		AvatarUrl:   profile.AvatarURL(),
		IsAdmin:     slices.Contains(s.cfg.AdminDiscordIDs, profile.ID),
	})
	if err != nil {
		return Session{}, err
	}
	s.metrics.Login("discord")
	return s.createSession(ctx, user.ID)
}

// DevLogin logs in a fake user without Discord. Only wired up when
// DEV_LOGIN_ENABLED is set.
func (s *Service) DevLogin(ctx context.Context, username string, admin bool) (Session, error) {
	user, err := s.upsertUser(ctx, "dev:"+username, store.UpdateUserProfileParams{
		Username:    username,
		DisplayName: username,
		IsAdmin:     admin,
	})
	if err != nil {
		return Session{}, err
	}
	s.metrics.Login("dev")
	return s.createSession(ctx, user.ID)
}

// Authenticate resolves a session token to its user.
func (s *Service) Authenticate(ctx context.Context, token string) (store.User, error) {
	row, err := s.store.GetSessionUser(ctx, store.GetSessionUserParams{
		TokenHash: hashToken(token),
		Now:       time.Now().UTC(),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return store.User{}, domain.ErrUnauthenticated
	}
	if err != nil {
		return store.User{}, fmt.Errorf("get session: %w", err)
	}
	return row.User, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.store.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// PurgeExpiredSessions removes sessions that can no longer be used.
func (s *Service) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	return s.store.DeleteExpiredSessions(ctx, time.Now().UTC())
}

// upsertUser creates the user on first login (paying the welcome bonus) and
// refreshes their profile on every later one.
func (s *Service) upsertUser(ctx context.Context, discordID string, profile store.UpdateUserProfileParams) (store.User, error) {
	var user store.User
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		existing, err := q.GetUserByDiscordID(ctx, discordID)
		if err == nil {
			profile.ID = existing.ID
			user, err = q.UpdateUserProfile(ctx, profile)
			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("get user: %w", err)
		}

		user, err = q.CreateUser(ctx, store.CreateUserParams{
			DiscordID:   discordID,
			Username:    profile.Username,
			DisplayName: profile.DisplayName,
			AvatarUrl:   profile.AvatarUrl,
			IsAdmin:     profile.IsAdmin,
		})
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		if s.cfg.StartingBalance == 0 {
			return nil
		}

		user.Balance, err = q.CreditUser(ctx, store.CreditUserParams{ID: user.ID, Amount: s.cfg.StartingBalance})
		if err != nil {
			return fmt.Errorf("credit signup bonus: %w", err)
		}
		return q.CreateLedgerEntry(ctx, store.CreateLedgerEntryParams{
			UserID:       user.ID,
			Delta:        s.cfg.StartingBalance,
			Reason:       domain.LedgerReasonSignupBonus,
			BalanceAfter: user.Balance,
		})
	})
	return user, err
}

func (s *Service) createSession(ctx context.Context, userID int64) (Session, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, fmt.Errorf("generate session token: %w", err)
	}
	session := Session{
		Token:     base64.RawURLEncoding.EncodeToString(raw),
		ExpiresAt: time.Now().UTC().Add(s.cfg.SessionTTL),
	}
	err := s.store.CreateSession(ctx, store.CreateSessionParams{
		TokenHash: hashToken(session.Token),
		UserID:    userID,
		ExpiresAt: session.ExpiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return session, nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
