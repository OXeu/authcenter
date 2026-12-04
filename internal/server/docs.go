package server

import (
	"cmp"
	"html"
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/OXeu/authcenter"
)

func (s *Server) mountDocs(r *gin.Engine) {
	r.GET("/docs", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/docs/") })
	r.GET("/docs/*page", s.serveDocs)
}

func (s *Server) serveDocs(c *gin.Context) {
	name := strings.TrimPrefix(c.Param("page"), "/")
	name, raw := strings.CutSuffix(name, ".md")
	if name == "" {
		name = "index"
	}
	switch name {
	case "index", "api", "configuration", "security", "mcp", "oidc":
	default:
		c.Status(http.StatusNotFound)
		return
	}
	if raw {
		source, err := authcenter.Documentation.ReadFile("docs/" + name + ".md")
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		body := s.docReplacements(c, false).Replace(string(source))
		c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(body))
		return
	}
	body, err := authcenter.RenderedDocumentation.ReadFile(".tmp/docs/" + name + ".html")
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	s.render(c, http.StatusOK, gin.H{
		"Page": "docs", "Title": "nav.docs", "DocPage": name,
		"DocumentHTML": template.HTML(s.docReplacements(c, true).Replace(string(body))), //nolint:gosec // Raw Markdown HTML is disabled, and all replacements are HTML-escaped.
	})
}

func (s *Server) docReplacements(c *gin.Context, rendered bool) *strings.Replacer {
	publicURL := strings.TrimRight(s.cfg.PublicURL, "/")
	if publicURL == "" {
		scheme := "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
		publicURL = scheme + "://" + c.Request.Host
	}
	const configPlaceholder = "https://config.example.com"
	configURL := cmp.Or(s.cfg.ConfigCenterURL, configPlaceholder)
	if rendered {
		publicURL = html.EscapeString(publicURL)
		configURL = html.EscapeString(configURL)
	}
	return strings.NewReplacer("https://auth.example", publicURL, configPlaceholder, configURL)
}

func serveDocStyles(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=3600")
	serveStaticFile(c, authcenter.RenderedDocumentation, ".tmp/docs/shiki.css")
}
