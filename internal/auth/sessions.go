package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/OXeu/authcenter/internal/store"
	"github.com/gin-gonic/gin"
)

const (
	accountsCookie = "ac_sessions"
	maxAccounts    = 8
)

type browserSessionsKey struct{}

func browserSessions(ctx context.Context) []store.SessionAccount {
	sessions, ok := ctx.Value(browserSessionsKey{}).([]store.SessionAccount)
	if !ok {
		return nil
	}
	return sessions
}

// AccountsFromContext returns the signed-in users in most-recently-active order.
func AccountsFromContext(ctx context.Context) []store.User {
	accounts := uniqueAccounts(browserSessions(ctx))
	users := make([]store.User, 0, len(accounts))
	for _, account := range accounts {
		users = append(users, account.User)
	}
	return users
}

func uniqueAccounts(sessions []store.SessionAccount) []store.SessionAccount {
	accounts := make([]store.SessionAccount, 0, min(len(sessions), maxAccounts))
	seen := make(map[uint]bool, len(sessions))
	for _, session := range sessions {
		if seen[session.UserID] {
			continue
		}
		accounts = append(accounts, session)
		if len(accounts) == maxAccounts {
			break
		}
		seen[session.UserID] = true
	}
	return accounts
}

func (a *Authenticator) resolveBrowserSessions(c *gin.Context) error {
	activeID, raw := browserCookie(c, sessionCookie), browserCookie(c, accountsCookie)
	ids := make([]string, 0, maxAccounts+1)
	if activeID != "" {
		ids = append(ids, activeID)
	}
	limit := len(ids) + maxAccounts
	for id := range strings.SplitSeq(raw, ".") {
		if id == "" || len(id) > 64 || slices.Contains(ids, id) {
			continue
		}
		ids = append(ids, id)
		if len(ids) == limit {
			break
		}
	}
	if len(ids) == 0 && raw == "" {
		return nil
	}
	ctx := c.Request.Context()
	found, err := a.store.SessionUsers(ctx, ids)
	if err != nil {
		return fmt.Errorf("resolve browser sessions: %w", err)
	}
	byID := make(map[string]store.SessionAccount, len(found))
	for _, account := range found {
		byID[account.ID] = account
	}
	sessions := make([]store.SessionAccount, 0, len(found))
	for _, id := range ids {
		if account, ok := byID[id]; ok {
			sessions = append(sessions, account)
		}
	}
	c.Request = c.Request.WithContext(context.WithValue(ctx, browserSessionsKey{}, sessions))
	if activeID != "" {
		if active, ok := byID[activeID]; ok {
			setActiveIdentity(c, active)
		} else {
			setBrowserCookie(c, sessionCookie, "", time.Time{})
		}
	}
	value, expiry := accountCookieValue(sessions)
	if value != raw {
		setBrowserCookie(c, accountsCookie, value, expiry)
	}
	return nil
}

// Login creates a session and makes it the active account in this browser.
func (a *Authenticator) Login(c *gin.Context, userID uint) error {
	id, err := randomToken(32)
	if err != nil {
		return err
	}
	csrf, err := randomToken(32)
	if err != nil {
		return err
	}
	now := a.now()
	sess := store.Session{ID: id, UserID: userID, CSRFToken: csrf, CreatedAt: now, ExpiresAt: now.Add(a.ttl)}
	sessions := []store.SessionAccount{{Session: sess}}
	var replaced []string
	ctx := c.Request.Context()
	for _, account := range browserSessions(ctx) {
		if account.UserID == userID {
			replaced = append(replaced, account.ID)
		} else {
			sessions = append(sessions, account)
		}
	}
	if err := a.store.CreateSession(ctx, sess, replaced...); err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	setBrowserCookie(c, sessionCookie, id, sess.ExpiresAt)
	writeAccountsCookie(c, sessions)
	c.Set("ac_csrf", csrf)
	return nil
}

// SwitchAccount makes an existing browser session active.
func (a *Authenticator) SwitchAccount(c *gin.Context, userID uint) (store.User, error) {
	ctx := c.Request.Context()
	sessions := uniqueAccounts(browserSessions(ctx))
	index := slices.IndexFunc(sessions, func(account store.SessionAccount) bool { return account.UserID == userID })
	if index == -1 {
		return store.User{}, fmt.Errorf("switch account: %w", store.ErrNotFound)
	}
	account := sessions[index]
	copy(sessions[1:index+1], sessions[:index])
	sessions[0] = account
	c.Request = c.Request.WithContext(context.WithValue(ctx, browserSessionsKey{}, sessions))
	setActiveIdentity(c, account)
	setBrowserCookie(c, sessionCookie, account.ID, account.ExpiresAt)
	writeAccountsCookie(c, sessions)
	return account.User, nil
}

// Logout deletes the active session and keeps the other accounts signed in.
func (a *Authenticator) Logout(c *gin.Context) error {
	ctx := c.Request.Context()
	activeID := browserCookie(c, sessionCookie)
	if activeID != "" {
		if err := a.store.DeleteSession(ctx, activeID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("logout: %w", err)
		}
	}
	sessions := slices.DeleteFunc(uniqueAccounts(browserSessions(ctx)), func(account store.SessionAccount) bool {
		return account.ID == activeID
	})
	c.Request = c.Request.WithContext(context.WithValue(ctx, browserSessionsKey{}, sessions))
	c.Request = c.Request.WithContext(WithIdentity(c.Request.Context(), Identity{}))
	c.Set("ac_csrf", "")
	setBrowserCookie(c, sessionCookie, "", time.Time{})
	writeAccountsCookie(c, sessions)
	return nil
}

func setActiveIdentity(c *gin.Context, account store.SessionAccount) {
	c.Request = c.Request.WithContext(WithIdentity(c.Request.Context(), Identity{User: &account.User, Role: account.User.Role}))
	c.Set("ac_csrf", account.CSRFToken)
}

func browserCookie(c *gin.Context, name string) string {
	value, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return value
}

func accountCookieValue(sessions []store.SessionAccount) (string, time.Time) {
	accounts := uniqueAccounts(sessions)
	ids := make([]string, 0, len(accounts))
	var expiry time.Time
	for _, account := range accounts {
		ids = append(ids, account.ID)
		if account.ExpiresAt.After(expiry) {
			expiry = account.ExpiresAt
		}
	}
	return strings.Join(ids, "."), expiry
}

func writeAccountsCookie(c *gin.Context, sessions []store.SessionAccount) {
	value, expiry := accountCookieValue(sessions)
	setBrowserCookie(c, accountsCookie, value, expiry)
}

func setBrowserCookie(c *gin.Context, name, value string, expiry time.Time) {
	cookie := http.Cookie{
		Name: name, Value: value, Path: "/", HttpOnly: true, Expires: expiry,
		Secure: c.Request.TLS != nil || c.GetBool("secureCookies"), SameSite: http.SameSiteLaxMode,
	}
	if value == "" {
		cookie.MaxAge = -1
	}
	header := c.Writer.Header()
	header["Set-Cookie"] = slices.DeleteFunc(header.Values("Set-Cookie"), func(existing string) bool {
		return strings.HasPrefix(existing, name+"=")
	})
	http.SetCookie(c.Writer, &cookie)
}
