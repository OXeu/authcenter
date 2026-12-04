package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/OXeu/authcenter/internal/store"
)

// Authenticator resolves browser sessions and API keys.
type Authenticator struct {
	store Store
	ttl   time.Duration
	now   func() time.Time
}

const (
	sessionCookie = "ac_session"
	csrfHeader    = "X-CSRF-Token"
)

// Store is the subset of persistence the authenticator needs.
type Store interface {
	APIKeyByDigest(ctx context.Context, digest [32]byte) (store.APIKey, error)
	TouchAPIKey(ctx context.Context, id uint) error
	UserByID(ctx context.Context, id uint) (store.User, error)
	SessionUsers(ctx context.Context, ids []string) ([]store.SessionAccount, error)
	CreateSession(ctx context.Context, sess store.Session, replaceIDs ...string) error
	DeleteSession(ctx context.Context, id string) error
}

// Config is the upstream identity provider configuration.
type Config struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	Scopes       []string
	RedirectURL  string
	GroupsClaim  string
}

// Enabled reports whether OAuth login is configured.
func (c Config) Enabled() bool {
	return c.IssuerURL != "" && c.ClientID != "" && c.ClientSecret != ""
}

// Identity is the authenticated principal of a request.
type Identity struct {
	APIKey *store.APIKey
	User   *store.User
	Role   store.Role
}

// CanWrite reports whether the principal may change configuration.
func (i Identity) CanWrite() bool {
	return i.Role.CanWrite()
}

// New builds an Authenticator.
func New(s Store, ttl time.Duration) *Authenticator {
	return &Authenticator{
		store: s,
		ttl:   ttl,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

type identityKey struct{}

// FromContext returns the principal stored on the request context.
func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(identityKey{}).(Identity)
	return id, ok
}

// WithIdentity returns a copy of ctx carrying id.
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}

// CSRF returns the token issued with the current session.
func CSRF(c *gin.Context) string {
	tok, ok := c.Get("ac_csrf")
	if !ok {
		return ""
	}
	str, ok := tok.(string)
	if !ok {
		return ""
	}
	return str
}

// RequireUser sends browsers to the login page unless a session exists, and
// answers 401 to API clients.
func RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := FromContext(c.Request.Context())
		if ok && id.User != nil {
			c.Next()
			return
		}
		if c.Request.Method == http.MethodGet && !strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "login required"})
	}
}

// RequireWriter aborts with 403 unless the principal may write.
func RequireWriter() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := FromContext(c.Request.Context())
		if !ok || !id.CanWrite() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "write access required"})
			return
		}
		c.Next()
	}
}

// RequireAdmin aborts with 403 unless the principal is an administrator.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := FromContext(c.Request.Context())
		if !ok || id.Role != store.RoleAdmin || id.User == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin required"})
			return
		}
		c.Next()
	}
}

// BrowserMiddleware resolves the session and enforces the CSRF token on the
// same routes, so every page and JSON call behind it behaves alike.
func (a *Authenticator) BrowserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/") && len(c.Request.Header.Values("Authorization")) > 0 {
			if a.authenticateKey(c) {
				c.Next()
			}
			return
		}
		if err := a.resolveBrowserSessions(c); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "session lookup failed"})
			return
		}
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		id, ok := FromContext(c.Request.Context())
		if c.Request.Method == http.MethodPost && c.Request.URL.Path == "/oauth/authorize" && c.ContentType() == "application/x-www-form-urlencoded" {
			c.Next()
			return
		}
		if !ok || id.User == nil {
			c.Next()
			return
		}
		if subtleCompare(CSRF(c), c.GetHeader(csrfHeader)) != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "invalid csrf token"})
			return
		}
		c.Next()
	}
}

func subtleCompare(a, b string) error {
	if a == "" || subtle.ConstantTimeCompare([]byte(a), []byte(b)) != 1 {
		return errors.New("token mismatch")
	}
	return nil
}

func randomToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

var sweepOnce sync.Once

// SweepExpiredSessions periodically drops expired sessions until ctx ends.
func (a *Authenticator) SweepExpiredSessions(ctx context.Context, interval time.Duration) {
	sweeper, ok := a.store.(interface {
		DeleteExpiredSessions(ctx context.Context) error
	})
	if !ok {
		return
	}
	sweepOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if sweeper.DeleteExpiredSessions(ctx) == nil {
						continue
					}
				}
			}
		}()
	})
}
