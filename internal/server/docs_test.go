package server

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/OXeu/authcenter"
)

func TestDocumentation(t *testing.T) {
	const publicURL = "https://sso.acme.test"
	const publicPlaceholder = "https://auth.example"
	const configURL = "https://config.acme.test/settings&config"
	const configPlaceholder = "https://config.example.com"
	srv, r, _ := testServer(t, false)
	srv.cfg.PublicURL = publicURL + "///"
	srv.cfg.ConfigCenterURL = configURL
	srv.cfg.DatabaseDSN = "file:docs-test-private-db?mode=memory"
	srv.cfg.EncryptionKey = []byte("docs-test-encryption-key-of-32b!")
	srv.cfg.OAuth.ClientSecret = "docs-test-oauth-secret"
	srv.cfg.ResendKey = "docs-test-mail-key"
	srv.cfg.Values = map[string]string{
		"AC_CONFIGCENTER_API_KEY": "cc_docs_bootstrap_test_key",
		"AC_DB":                   srv.cfg.DatabaseDSN,
		"AC_ENCRYPTION_KEY":       base64.StdEncoding.EncodeToString(srv.cfg.EncryptionKey),
		"AC_OAUTH_CLIENT_SECRET":  srv.cfg.OAuth.ClientSecret,
		"AC_OIDC_SIGNING_KEYS":    signingConfiguration(t),
		"AC_RESEND_API_KEY":       srv.cfg.ResendKey,
	}
	secrets := map[string]string{
		"decoded encryption key": string(srv.cfg.EncryptionKey),
		"database path":          "docs-test-private-db",
	}
	maps.Copy(secrets, srv.cfg.Values)

	for _, name := range []string{"index", "api", "configuration", "security", "mcp", "oidc"} {
		source, err := authcenter.Documentation.ReadFile("docs/" + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		rendered, err := authcenter.RenderedDocumentation.ReadFile(".tmp/docs/" + name + ".html")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(source), publicPlaceholder) {
			t.Fatalf("%s: missing public URL placeholder", name)
		}
		for _, placeholder := range []string{publicPlaceholder, configPlaceholder} {
			if want := strings.Count(string(source), placeholder); strings.Count(string(rendered), placeholder) != want {
				t.Fatalf("%s: expected %d intact %s placeholders after rendering", name, want, placeholder)
			}
		}

		for _, suffix := range []string{"", ".md"} {
			path := "/docs/" + name + suffix
			t.Run(path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
				body := rec.Body.String()
				contentType := "text/html"
				marker := "<h1>"
				if suffix == ".md" {
					contentType = "text/markdown"
					marker = "# "
				}
				if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), contentType) || !strings.Contains(body, marker) {
					t.Fatalf("unexpected documentation response: %d %s", rec.Code, rec.Header().Get("Content-Type"))
				}
				if !strings.Contains(body, publicURL) || strings.Contains(body, publicPlaceholder) || strings.Contains(body, configPlaceholder) {
					t.Fatal("documentation URLs were not substituted")
				}
				for key, value := range secrets {
					if strings.Contains(body, value) {
						t.Errorf("response exposed %s", key)
					}
				}
				if suffix == ".md" {
					want := strings.NewReplacer(publicPlaceholder, publicURL, configPlaceholder, configURL).Replace(string(source))
					if body != want {
						t.Fatal("expected Markdown source with only the URLs substituted")
					}
					return
				}
				want := strings.NewReplacer(publicPlaceholder, publicURL, configPlaceholder, strings.ReplaceAll(configURL, "&", "&amp;")).Replace(string(rendered))
				if !strings.Contains(body, want) {
					t.Fatal("expected rendered documentation with only the URLs substituted")
				}
				if !strings.Contains(body, `/static/app/main-`) || strings.Contains(body, `/static/docs.css`) {
					t.Fatal("documentation must use the shared stylesheet")
				}
				if !strings.Contains(body, `/static/docs/shiki.css`) {
					t.Fatal("missing static token stylesheet")
				}
				if !strings.Contains(body, `class="shiki `) || !strings.Contains(body, `shiki-token-`) {
					t.Fatal("code blocks were not prerendered")
				}
				if strings.Contains(body, ` style="`) {
					t.Fatal("inline styles violate the CSP")
				}
				if !strings.Contains(body, `<main id="main" tabindex="-1">`) ||
					!strings.Contains(body, `<article class="document-content"`) {
					t.Fatal("missing standalone documentation grid column")
				}
				_, tail, ok := strings.Cut(body, `<script id="page-data" type="application/json">`)
				if !ok {
					t.Fatal("missing shared bootstrap")
				}
				raw, _, _ := strings.Cut(tail, "</script>")
				var data struct {
					Page     string `json:"page"`
					DocPage  string `json:"docPage"`
					LoggedIn bool   `json:"loggedIn"`
				}
				if err := json.Unmarshal([]byte(raw), &data); err != nil {
					t.Fatal(err)
				}
				if data.Page != "docs" || data.DocPage != name || data.LoggedIn {
					t.Fatalf("invalid public page data: %+v", data)
				}
			})
		}
	}
	for _, path := range []string{"/docs/commits.md", "/docs/missing", "/docs/../README.md"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
	}
}

func TestDocumentationRequestOriginFallback(t *testing.T) {
	srv, router, _ := testServer(t, false)
	srv.cfg.PublicURL = ""
	for _, origin := range []string{"http://docs.acme.test:8080", "https://docs.acme.test"} {
		for _, path := range []string{"/docs/configuration", "/docs/configuration.md"} {
			t.Run(origin+path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, origin+path, http.NoBody))
				body := rec.Body.String()
				if rec.Code != http.StatusOK || !strings.Contains(body, origin+"/api/v1/settings") {
					t.Fatal("expected documentation to use the request origin")
				}
				if !strings.Contains(body, "https://config.example.com") {
					t.Fatal("expected a ConfigCenter example URL without a configured endpoint")
				}
			})
		}
	}
}

func TestDocumentationFollowsRefreshedRuntimeConfig(t *testing.T) {
	f, client := settingsFlow(t)
	const configURL = "https://config.acme.test"
	const publicURL = "https://refreshed.acme.test"
	f.srv.cfg.ConfigCenterURL = configURL
	if err := client.PutMany(t.Context(), map[string]string{"AC_PUBLIC_URL": publicURL}); err != nil {
		t.Fatal(err)
	}
	if got := f.request(http.MethodPost, "/api/v1/settings/refresh", nil); got.Code != http.StatusOK {
		t.Fatalf("refresh = %d", got.Code)
	}
	for _, path := range []string{"/docs/configuration", "/docs/configuration.md"} {
		rec := httptest.NewRecorder()
		f.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, publicURL+"/api/v1/settings") || !strings.Contains(body, configURL) {
			t.Errorf("%s: expected the refreshed public URL and the bootstrap ConfigCenter URL", path)
		}
	}
}

func TestDocumentationEscapesRuntimeValues(t *testing.T) {
	srv, router, _ := testServer(t, false)
	srv.cfg.PublicURL = `https://sso.acme.test/&<b data-doc-marker="test">'</b>`
	for _, path := range []string{"/docs/mcp", "/docs/mcp.md"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
			if rec.Code != http.StatusOK {
				t.Fatalf("documentation = %d", rec.Code)
			}
			body := rec.Body.String()
			if strings.HasSuffix(path, ".md") {
				if !strings.Contains(body, srv.cfg.PublicURL+"/mcp") {
					t.Fatal("expected the original value in Markdown")
				}
				return
			}
			const escaped = `https://sso.acme.test/&amp;&lt;b data-doc-marker=&#34;test&#34;&gt;&#39;&lt;/b&gt;`
			if !strings.Contains(body, escaped+"/mcp") || strings.Contains(body, `<b data-doc-marker=`) {
				t.Fatal("expected an HTML-escaped documentation URL")
			}
		})
	}
}

func TestDocumentationTokenStyles(t *testing.T) {
	_, router, _ := testServer(t, false)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/docs/shiki.css", http.NoBody))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("styles = %d", rec.Code)
	}
	for _, marker := range []string{".shiki-token-", "--shiki-light:", "--shiki-dark:"} {
		if !strings.Contains(rec.Body.String(), marker) {
			t.Fatalf("missing %s", marker)
		}
	}
}
