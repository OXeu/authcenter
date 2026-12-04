package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"

	"github.com/OXeu/authcenter/internal/auth"
	"github.com/OXeu/authcenter/internal/store"
)

const oauthStateCookie = "ac_oauth_state"

// MountOAuth registers the login, callback and logout routes.
func (s *Server) MountOAuth(r *gin.Engine) {
	r.GET("/login", s.loginPage)
	r.GET("/auth/login", s.oauthStart)
	r.GET("/oauth/callback", s.oauthCallback)
	r.POST("/auth/accounts/switch", s.switchAccount)
	r.POST("/logout", s.logout)
}

func addingAccount(c *gin.Context) bool {
	return c.Query("add") == "1" || c.Query("switch") == "1"
}

func (s *Server) loginPage(c *gin.Context) {
	add := addingAccount(c)
	if _, loggedIn := s.me(c); loggedIn && !add {
		c.Redirect(http.StatusFound, s.loginDestination(c))
		return
	}
	s.render(c, http.StatusOK, gin.H{
		"Title":       "login.title",
		"LoginFailed": s.loginError(c),
		"AddAccount":  add,
	})
}

func (s *Server) switchAccount(c *gin.Context) {
	if _, loggedIn := s.me(c); !loggedIn {
		origins := c.Request.Header.Values("Origin")
		if c.GetHeader("X-Authcenter-Request") != "1" || len(origins) > 1 ||
			len(origins) == 1 && origins[0] != "" && origins[0] != s.cfg.PublicURL {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid account switch request"})
			return
		}
	}
	var in struct {
		UserID   uint   `json:"user_id"`
		ReturnTo string `json:"return_to"`
	}
	if err := bindJSON(c, &in); err != nil {
		s.fail(c, err)
		return
	}
	if _, err := s.authenticator.SwitchAccount(c, in.UserID); err != nil {
		s.fail(c, err)
		return
	}
	target := in.ReturnTo
	if !safeAccountReturn(target) {
		target = s.loginDestination(c)
	}
	c.JSON(http.StatusOK, gin.H{"redirect": target})
}

func safeAccountReturn(target string) bool {
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") ||
		strings.Contains(target, "\\") || strings.ContainsFunc(target, unicode.IsControl) {
		return false
	}
	parsed, err := url.Parse(target)
	return err == nil && parsed.Host == "" && !strings.HasPrefix(parsed.Path, "//") &&
		!strings.Contains(parsed.Path, "\\") && !strings.ContainsFunc(parsed.Path, unicode.IsControl)
}

func (s *Server) providerName() string {
	if s.oauth == nil {
		return "single sign-on"
	}
	if d, ok := s.oauth.(interface{ Name() string }); ok {
		return d.Name()
	}
	return "identity provider"
}

func (s *Server) oauthStart(c *gin.Context) {
	if s.oauth == nil {
		s.redirectWithError(c, "oauth_disabled")
		return
	}
	redirectURL, stateBlob, err := s.oauth.Start(c.Request.Context())
	if err != nil {
		s.redirectWithError(c, "oauth_unavailable")
		return
	}
	if addingAccount(c) {
		target, err := url.Parse(redirectURL)
		if err != nil {
			s.redirectWithError(c, "oauth_unavailable")
			return
		}
		query := target.Query()
		query.Set("prompt", "select_account")
		target.RawQuery = query.Encode()
		redirectURL = target.String()
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    stateBlob,
		Path:     "/oauth/callback",
		HttpOnly: true,
		Secure:   c.Request.TLS != nil || c.GetBool("secureCookies"),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((10 * time.Minute).Seconds()),
	})
	c.Redirect(http.StatusFound, redirectURL)
}

func (s *Server) oauthCallback(c *gin.Context) {
	clearCookie(c, oauthStateCookie, "/oauth/callback")
	if s.oauth == nil {
		s.redirectWithError(c, "oauth_disabled")
		return
	}
	stateBlob, err := c.Cookie(oauthStateCookie)
	if err != nil {
		s.redirectWithError(c, "missing_state")
		return
	}
	if c.Query("error") != "" {
		s.redirectWithError(c, "denied")
		return
	}
	claims, err := s.oauth.Finish(c.Request.Context(), c.Query("code"), c.Query("state"), stateBlob)
	if err != nil {
		s.log.Error("oauth callback failed", "error", err)
		s.redirectWithError(c, "oauth_failed")
		return
	}
	identity, err := s.identityFromClaims(claims)
	if err != nil {
		s.redirectWithError(c, "no_account")
		return
	}
	user, err := s.store.LinkOAuthUser(c.Request.Context(), identity)
	if errors.Is(err, store.ErrRegistrationClosed) {
		s.redirectWithError(c, "registration_closed")
		return
	}
	if err != nil {
		s.redirectWithError(c, "no_account")
		return
	}
	if err := s.authenticator.Login(c, user.ID); err != nil {
		s.redirectWithError(c, "session_failed")
		return
	}
	c.Redirect(http.StatusFound, s.loginDestination(c))
}

func (s *Server) identityFromClaims(claims auth.Claims) (store.Identity, error) {
	role := s.decideRole(claims)
	email := strings.ToLower(strings.TrimSpace(claims.Email))
	issuer := strings.TrimRight(claims.Issuer, "/")
	if claims.Sub == "" || issuer == "" {
		return store.Identity{
			EmailVerified: claims.EmailVerified,
		}, fmt.Errorf("claims incomplete: %w", errNoAccount)
	}
	name := claims.Name
	if email == "" || strings.HasSuffix(email, "@users.noreply.github.com") {
		// Providers without a public email (GitHub) yield GitHub's no-reply
		// address or none; an issuer-scoped address keeps the account stable.
		email = claims.Sub + "@" + issuerHost(issuer)
	}
	if name == "" {
		name = strings.SplitN(email, "@", 2)[0]
	}
	return store.Identity{
		EmailVerified: claims.EmailVerified,
		Issuer:        issuer,
		Sub:           claims.Sub,
		Email:         email,
		Name:          name,
		AvatarURL:     claims.Picture,
		Role:          role,
		Now:           time.Now().UTC(),
	}, nil
}

func issuerHost(issuer string) string {
	u, err := url.Parse(issuer)
	if err != nil || u.Host == "" {
		return "users.invalid"
	}
	return u.Host
}

func (s *Server) decideRole(claims auth.Claims) store.Role {
	if s.groupPolicy.AdminIn(claims.Groups) {
		return store.RoleAdmin
	}
	return s.groupPolicy.RoleFor(claims.Groups)
}

func (s *Server) logout(c *gin.Context) {
	if err := s.authenticator.Logout(c); err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	c.Redirect(http.StatusFound, "/login")
}

func clearCookie(c *gin.Context, name, path string) {
	http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: "", Path: path, MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

var errNoAccount = errors.New("oauth principal has no usable account")
