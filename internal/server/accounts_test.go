package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/OXeu/authcenter/internal/store"
)

const switchAccountPath = "/auth/accounts/switch"

func browserOAuthLogin(t *testing.T, f *flows, idp *fakeIdP, code, destination string, add bool) {
	t.Helper()
	target := "/auth/login"
	if add {
		target += "?add=1"
	}
	start := f.request(http.MethodGet, target, nil)
	location, err := url.Parse(start.Header().Get("Location"))
	if err != nil || start.Code != http.StatusFound ||
		(location.Query().Get("prompt") == "select_account") != add {
		t.Fatalf("unexpected upstream sign-in redirect: %d %v", start.Code, err)
	}
	state, nonce := startState(t, f)
	idp.lastNonce = nonce
	callback := f.request(http.MethodGet, "/oauth/callback?code="+code+"&state="+url.QueryEscape(state), nil)
	if callback.Code != http.StatusFound || callback.Header().Get("Location") != destination {
		t.Fatalf("unexpected callback: %d %s", callback.Code, callback.Header().Get("Location"))
	}
	me := f.request(http.MethodGet, "/api/v1/me", nil)
	if me.Code != http.StatusOK {
		t.Fatalf("sign-in left no active session: %d", me.Code)
	}
	f.csrf = responseJSON(t, me)["csrf"].(string)
}

func pageAccounts(t *testing.T, f *flows, path string) []any {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, http.NoBody)
	request.Header.Set("X-Center-Navigation", "1")
	request.Header.Set("Accept", "application/json")
	for _, cookie := range f.cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	f.router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("page %s: %d", path, response.Code)
	}
	data := responseJSON(t, response)["data"].(map[string]any)
	return data["accounts"].([]any)
}

func expectBrowserSessions(t *testing.T, f *flows, want ...string) {
	t.Helper()
	cookie := f.cookies["ac_sessions"]
	if cookie == nil {
		t.Fatal("missing accounts cookie")
	}
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" ||
		cookie.Secure != strings.HasPrefix(f.srv.cfg.PublicURL, "https://") || !cookie.Expires.After(time.Now()) {
		t.Fatal("incorrect accounts cookie attributes")
	}
	if !slices.Equal(strings.Split(cookie.Value, "."), want) {
		t.Fatal("unexpected list or ordering in the accounts cookie")
	}
}

func TestBrowserAccountLifecycle(t *testing.T) {
	srv, router, idp := testServer(t, true)
	srv.cfg.PublicURL = "https://cc.test"
	f := &flows{t: t, srv: srv, router: router, cookies: map[string]*http.Cookie{}}
	browserOAuthLogin(t, f, idp, "good", "/applications", false)
	first := f.cookies["ac_session"].Value
	danaCSRF := f.csrf
	dana, err := srv.store.UserByEmail(t.Context(), "dana@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got := f.request(http.MethodGet, "/login", nil); got.Code != http.StatusFound || got.Header().Get("Location") != "/applications" {
		t.Fatalf("ordinary signed-in login page: %d", got.Code)
	}
	delete(f.cookies, "ac_sessions")
	f.request(http.MethodGet, "/applications", nil)
	expectBrowserSessions(t, f, first)
	browserOAuthLogin(t, f, idp, "other", "/applications", true)
	second := f.cookies["ac_session"].Value
	otherCSRF := f.csrf
	other, err := srv.store.UserByEmail(t.Context(), "other@example.com")
	if err != nil {
		t.Fatal(err)
	}
	expectBrowserSessions(t, f, second, first)
	if first == second || danaCSRF == otherCSRF {
		t.Fatal("accounts shared session credentials")
	}
	for _, path := range []string{"/login?add=1", "/login?switch=1"} {
		accounts := pageAccounts(t, f, path)
		if len(accounts) != 2 {
			t.Fatalf("login page shows %d accounts", len(accounts))
		}
		for i, user := range []store.User{other, dana} {
			got := accounts[i].(map[string]any)
			if len(got) != 6 || got["id"] != float64(user.ID) || got["name"] != user.Name ||
				got["email"] != user.Email || got["avatar_url"] != user.AvatarURL ||
				got["role"] != string(user.Role) || got["active"] != (i == 0) {
				t.Fatal("incorrect browser account metadata")
			}
		}
	}
	toDana := map[string]any{"user_id": dana.ID, "return_to": "/account?tab=security#main"}
	f.csrf = ""
	if got := f.request(http.MethodPost, switchAccountPath, toDana); got.Code != http.StatusForbidden {
		t.Fatalf("active account switch accepted without CSRF: %d", got.Code)
	}
	f.csrf = otherCSRF
	if got := f.request(http.MethodPost, switchAccountPath, toDana); got.Code != http.StatusOK ||
		responseJSON(t, got)["redirect"] != toDana["return_to"] || f.cookies["ac_session"].Value != first {
		t.Fatalf("switch did not restore Dana's session: %d", got.Code)
	}
	expectBrowserSessions(t, f, first, second)
	me := responseJSON(t, f.request(http.MethodGet, "/api/v1/me", nil))
	if me["email"] != dana.Email || me["role"] != string(dana.Role) || me["csrf"] != danaCSRF {
		t.Fatal("switch did not restore the active user's identity and CSRF token")
	}
	toOther := map[string]any{"user_id": other.ID}
	if got := f.request(http.MethodPost, switchAccountPath, toOther); got.Code != http.StatusForbidden {
		t.Fatalf("previous account's CSRF token accepted: %d", got.Code)
	}
	f.csrf = danaCSRF
	if got := f.request(http.MethodPost, switchAccountPath, toOther); got.Code != http.StatusOK {
		t.Fatalf("switch back: %d", got.Code)
	}
	browserOAuthLogin(t, f, idp, "good", "/applications", true)
	replacement := f.cookies["ac_session"].Value
	expectBrowserSessions(t, f, replacement, second)
	if replacement == first {
		t.Fatal("signing into an existing account reused the session")
	}
	if _, _, err := srv.store.SessionUser(t.Context(), first); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("previous same-account session remains valid", err)
	}
	if got := f.request(http.MethodPost, "/logout", nil); got.Code != http.StatusFound || f.cookies["ac_session"] != nil {
		t.Fatalf("sign out: %d", got.Code)
	}
	expectBrowserSessions(t, f, second)
	if _, _, err := srv.store.SessionUser(t.Context(), replacement); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("signed-out session remains valid", err)
	}
	accounts := pageAccounts(t, f, "/login")
	if len(accounts) != 1 || accounts[0].(map[string]any)["active"] != false ||
		accounts[0].(map[string]any)["email"] != other.Email {
		t.Fatal("login did not show the remaining account as inactive")
	}
	if got := f.request(http.MethodGet, "/api/v1/me", nil); got.Code != http.StatusUnauthorized {
		t.Fatalf("remaining account was automatically activated: %d", got.Code)
	}
	f.csrf = ""
	if got := f.request(http.MethodPost, switchAccountPath, toOther); got.Code != http.StatusOK ||
		f.cookies["ac_session"].Value != second || responseJSON(t, got)["redirect"] != "/applications" {
		t.Fatalf("switch after sign-out: %d", got.Code)
	}
	me = responseJSON(t, f.request(http.MethodGet, "/api/v1/me", nil))
	if me["email"] != other.Email || me["csrf"] != otherCSRF {
		t.Fatal("remaining account required reauthentication")
	}
}

func TestBrowserAccountSwitchRequestSecurity(t *testing.T) {
	f := newFlows(t)
	dana, err := f.srv.store.UserByEmail(t.Context(), "dana@example.com")
	if err != nil {
		t.Fatal(err)
	}
	roster := f.cookies["ac_sessions"]
	for _, tc := range []struct {
		name, header, origin, target string
		status                       int
	}{
		{name: "missing marker", origin: f.srv.cfg.PublicURL, status: http.StatusForbidden},
		{name: "untrusted origin", header: "1", origin: "https://evil.com", status: http.StatusForbidden},
		{name: "null origin", header: "1", origin: "null", status: http.StatusForbidden},
		{name: "network path", header: "1", target: "//evil.com", status: http.StatusOK},
		{name: "absolute URL", header: "1", origin: f.srv.cfg.PublicURL, target: "https://evil.com", status: http.StatusOK},
		{name: "backslash", header: "1", target: "/\\evil.com", status: http.StatusOK},
		{name: "control character", header: "1", target: "/\tevil.com", status: http.StatusOK},
		{name: "encoded slash", header: "1", target: "/%2fevil.com", status: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"user_id":` + strconv.FormatUint(uint64(dana.ID), 10) + `,"return_to":` + strconv.Quote(tc.target) + `}`
			request := httptest.NewRequest(http.MethodPost, switchAccountPath, strings.NewReader(body))
			request.AddCookie(roster)
			request.Header.Set("X-Authcenter-Request", tc.header)
			request.Header.Set("Origin", tc.origin)
			response := httptest.NewRecorder()
			f.router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("switch status: %d", response.Code)
			}
			if tc.status == http.StatusOK && responseJSON(t, response)["redirect"] != "/applications" {
				t.Fatal("unsafe redirect accepted")
			}
		})
	}
	noRoster := &flows{t: t, router: f.router, cookies: map[string]*http.Cookie{}}
	if got := noRoster.request(http.MethodPost, switchAccountPath, map[string]any{"user_id": dana.ID}); got.Code != http.StatusNotFound {
		t.Fatalf("a user ID alone was accepted: %d", got.Code)
	}
}

func TestBrowserAccountPruning(t *testing.T) {
	f := newFlows(t)
	active := f.cookies["ac_session"].Value
	admin, err := f.srv.store.UserByEmail(t.Context(), "dana@example.com")
	if err != nil {
		t.Fatal(err)
	}
	createUser := func(name string) store.User {
		t.Helper()
		user, err := f.srv.store.CreateUser(t.Context(), store.User{Name: name, Email: name + "@example.com", Role: store.RoleUser})
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	expired, banned, other := createUser("expired"), createUser("banned"), createUser("other")
	now := time.Now()
	for _, session := range []store.Session{
		{ID: "expired", UserID: expired.ID, CSRFToken: "expired-csrf", ExpiresAt: now.Add(-time.Minute)},
		{ID: "banned", UserID: banned.ID, CSRFToken: "banned-csrf", ExpiresAt: now.Add(time.Hour)},
		{ID: "other", UserID: other.ID, CSRFToken: "other-csrf", ExpiresAt: now.Add(2 * time.Hour)},
		{ID: "duplicate", UserID: admin.ID, CSRFToken: "duplicate-csrf", ExpiresAt: now.Add(time.Hour)},
	} {
		if err := f.srv.store.CreateSession(t.Context(), session); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.srv.store.SetUserBan(t.Context(), admin.ID, banned.ID, new(now.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	f.cookies["ac_sessions"].Value = "duplicate.expired.banned.missing.other.other." + active
	f.request(http.MethodGet, "/applications", nil)
	expectBrowserSessions(t, f, active, "other")
	if expiry := f.cookies["ac_sessions"].Expires; expiry.Before(now.Add(119 * time.Minute)) {
		t.Fatal("accounts cookie expires before the longest-lived session")
	}
	for _, user := range []store.User{expired, banned} {
		if got := f.request(http.MethodPost, switchAccountPath, map[string]any{"user_id": user.ID}); got.Code != http.StatusNotFound {
			t.Fatalf("invalid session was switchable: %d", got.Code)
		}
	}
	f.cookies["ac_session"].Value = "expired"
	if got := f.request(http.MethodGet, "/login", nil); got.Code != http.StatusOK || f.cookies["ac_session"] != nil {
		t.Fatalf("expired active cookie was not cleared: %d", got.Code)
	}
	expectBrowserSessions(t, f, active, "other")
}

func TestBrowserAccountLimit(t *testing.T) {
	srv, router, idp := testServer(t, true)
	f := &flows{t: t, srv: srv, router: router, cookies: map[string]*http.Cookie{}}
	browserOAuthLogin(t, f, idp, "good", "/applications", false)
	ids := []string{f.cookies["ac_session"].Value}
	var oldest uint
	for i := range 7 {
		id := "saved-" + strconv.Itoa(i)
		user, err := srv.store.CreateUser(t.Context(), store.User{Name: id, Email: id + "@example.com", Role: store.RoleUser})
		if err != nil {
			t.Fatal(err)
		}
		if err := srv.store.CreateSession(t.Context(), store.Session{
			ID: id, UserID: user.ID, CSRFToken: "csrf-" + id, ExpiresAt: time.Now().Add(time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
		oldest = user.ID
		ids = append(ids, id)
	}
	f.cookies["ac_sessions"].Value = strings.Join(ids, ".")
	browserOAuthLogin(t, f, idp, "other", "/applications", true)
	expectBrowserSessions(t, f, append([]string{f.cookies["ac_session"].Value}, ids[:7]...)...)
	if got := f.request(http.MethodPost, switchAccountPath, map[string]any{"user_id": oldest}); got.Code != http.StatusNotFound {
		t.Fatalf("evicted account was switchable: %d", got.Code)
	}
}

func TestAuthorizationAccountSelection(t *testing.T) {
	for _, mode := range []string{"switch", "add", "deny"} {
		t.Run(mode, func(t *testing.T) {
			srv, router, idp := testServer(t, true)
			f := &flows{t: t, srv: srv, router: router, cookies: map[string]*http.Cookie{}}
			enableOpenID(t, f)
			browserOAuthLogin(t, f, idp, "good", "/applications", false)
			client, secret := createClient(t, f, false)
			oldSession, oldCSRF := f.cookies["ac_session"], f.csrf
			if mode != "add" {
				browserOAuthLogin(t, f, idp, "other", "/applications", true)
				dana, err := srv.store.UserByEmail(t.Context(), "dana@example.com")
				if err != nil {
					t.Fatal(err)
				}
				if got := f.request(http.MethodPost, switchAccountPath, map[string]any{"user_id": dana.ID}); got.Code != http.StatusOK {
					t.Fatalf("restore Dana: %d", got.Code)
				}
				f.csrf = oldCSRF
			}
			query := openIDQuery(client, "openid email", "selection")
			query.Set("prompt", "select_account consent")
			start := f.request(http.MethodGet, "/oauth/authorize?"+query.Encode(), nil)
			consentPath := start.Header().Get("Location")
			if start.Code != http.StatusFound || !strings.HasPrefix(consentPath, "/oauth/authorize?request=") {
				t.Fatalf("account selection prompt refused: %d %s", start.Code, consentPath)
			}
			accounts := pageAccounts(t, f, consentPath)
			if len(accounts) == 0 || accounts[0].(map[string]any)["email"] != "dana@example.com" {
				t.Fatal("initial consent was shown for the wrong user")
			}
			if mode == "add" {
				pageAccounts(t, f, "/login?add=1")
				browserOAuthLogin(t, f, idp, "other", consentPath, true)
			} else {
				other, err := srv.store.UserByEmail(t.Context(), "other@example.com")
				if err != nil {
					t.Fatal(err)
				}
				target := map[string]any{"user_id": other.ID, "return_to": consentPath}
				if mode == "deny" {
					target["return_to"] = "//evil.com"
				}
				got := f.request(http.MethodPost, switchAccountPath, target)
				if got.Code != http.StatusOK || responseJSON(t, got)["redirect"] != consentPath {
					t.Fatalf("switch did not return to consent: %d", got.Code)
				}
				f.csrf = responseJSON(t, f.request(http.MethodGet, "/api/v1/me", nil))["csrf"].(string)
			}
			accounts = pageAccounts(t, f, consentPath)
			if len(accounts) != 2 || accounts[0].(map[string]any)["email"] != "other@example.com" ||
				accounts[0].(map[string]any)["active"] != true {
				t.Fatal("returned consent did not show the newly selected account")
			}
			decision := map[string]any{"request": f.cookies[authorizationCookie].Value, "approve": mode != "deny"}
			previous := &flows{t: t, router: f.router, csrf: oldCSRF, cookies: map[string]*http.Cookie{
				"ac_session": oldSession, authorizationCookie: f.cookies[authorizationCookie],
			}}
			if got := previous.request(http.MethodPost, "/oauth/authorize", decision); got.Code != http.StatusForbidden {
				t.Fatalf("previous account could consume rebound consent: %d", got.Code)
			}
			response := f.request(http.MethodPost, "/oauth/authorize", decision)
			if response.Code != http.StatusOK {
				t.Fatalf("newly selected account could not consume consent: %d", response.Code)
			}
			redirect, err := url.Parse(responseJSON(t, response)["redirect"].(string))
			if err != nil {
				t.Fatal(err)
			}
			code := redirect.Query().Get("code")
			if mode == "deny" {
				if code != "" || redirect.Query().Get("error") != "access_denied" {
					t.Fatal("the selected account could not deny authorization")
				}
				return
			}
			if code == "" {
				t.Fatal("missing code from consent")
			}
			tokens := exchange(t, f, client, secret, code, "")
			claims := verifiedIDClaims(t, f, tokens["id_token"].(string))
			other, err := srv.store.UserByEmail(t.Context(), "other@example.com")
			if err != nil || claims["email"] != "other@example.com" || claims["sub"] != strconv.FormatUint(uint64(other.ID), 10) {
				t.Fatal("ID token was issued for the wrong account", err)
			}
		})
	}
}
