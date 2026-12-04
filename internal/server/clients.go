package server

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OXeu/authcenter/internal/auth"
	"github.com/OXeu/authcenter/internal/store"
	"github.com/gin-gonic/gin"
)

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

var supportedScopes = []string{"openid", "profile", "email", "offline_access", mcpScope}

type clientInput struct {
	Name         *string   `json:"name"`
	Homepage     *string   `json:"homepage"`
	Logo         *string   `json:"logo"`
	RedirectURIs *[]string `json:"redirect_uris"`
	Public       bool      `json:"public"`
}

type clientView struct {
	store.OAuthClient
	HasLogo bool `json:"has_logo"`
}

func viewClient(client store.OAuthClient) clientView {
	return clientView{OAuthClient: client, HasLogo: len(client.Logo) > 0}
}

func validAppURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Host == "" || u.User != nil || u.Fragment != "" || strings.ContainsAny(raw, "\r\n") {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme != "http" {
		return false
	}
	host := u.Hostname()
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Zone() == "" && ip.IsPrivate()
}

func (in clientInput) apply(client *store.OAuthClient) ([]string, error) {
	var columns []string
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || len(*in.Name) > 100 {
			return nil, fmt.Errorf("%w: name must be nonempty and at most 100 bytes", errBadRequest)
		}
		client.Name = name
		columns = append(columns, "name")
	}
	if in.Homepage != nil {
		if *in.Homepage != "" && !validAppURL(*in.Homepage) {
			return nil, fmt.Errorf("%w: invalid homepage URL", errBadRequest)
		}
		client.Homepage = *in.Homepage
		columns = append(columns, "homepage")
	}
	if in.RedirectURIs != nil {
		if len(*in.RedirectURIs) == 0 || len(*in.RedirectURIs) > 20 {
			return nil, fmt.Errorf("%w: 1–20 callback URLs are required", errBadRequest)
		}
		client.RedirectURIs = slices.Clone(*in.RedirectURIs)
		columns = append(columns, "redirect_uris")
	}
	if in.Logo != nil && *in.Logo != "" {
		if err := setClientLogo(client, *in.Logo); err != nil {
			return nil, err
		}
		columns = append(columns, "logo", "logo_type")
	}
	return columns, nil
}

func setClientLogo(client *store.OAuthClient, value string) error {
	var declaredType string
	if dataURL, ok := strings.CutPrefix(value, "data:"); ok {
		metadata, encoded, _ := strings.Cut(dataURL, ",")
		mediaType, valid := strings.CutSuffix(metadata, ";base64")
		if !valid || (mediaType != "image/png" && mediaType != "image/jpeg") {
			return fmt.Errorf("%w: logo data URL must declare base64 PNG or JPEG", errBadRequest)
		}
		declaredType, value = mediaType, encoded
	}
	logo, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(logo) > 512*1024 {
		return fmt.Errorf("%w: logo must be a PNG or JPEG up to 512 KiB", errBadRequest)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(logo))
	if err != nil || cfg.Width > 1024 || cfg.Height > 1024 || cfg.Width < 1 || cfg.Height < 1 || (format != "png" && format != "jpeg") {
		return fmt.Errorf("%w: logo must be a PNG or JPEG up to 1024 × 1024 pixels", errBadRequest)
	}
	mediaType := "image/" + format
	if declaredType != "" && declaredType != mediaType {
		return fmt.Errorf("%w: logo image does not match its declared media type", errBadRequest)
	}
	if _, _, err := image.Decode(bytes.NewReader(logo)); err != nil {
		return fmt.Errorf("%w: invalid logo image", errBadRequest)
	}
	client.Logo, client.LogoType = logo, mediaType
	return nil
}

func (s *Server) apiClients(c *gin.Context) {
	clients, err := s.store.ListOAuthClients(c.Request.Context())
	if err != nil {
		s.fail(c, err)
		return
	}
	id, _ := auth.FromContext(c.Request.Context())
	visible := []clientView{}
	for _, client := range clients {
		if id.Role == store.RoleAdmin || client.OwnerID == id.User.ID {
			visible = append(visible, viewClient(client))
		}
	}
	c.JSON(http.StatusOK, gin.H{"clients": visible})
}

func (s *Server) apiCreateClient(c *gin.Context) {
	var in clientInput
	if err := bindJSON(c, &in); err != nil {
		s.fail(c, err)
		return
	}
	if in.Name == nil || in.RedirectURIs == nil {
		s.fail(c, fmt.Errorf("%w: name and redirect_uris are required", errBadRequest))
		return
	}
	var client store.OAuthClient
	if _, err := in.apply(&client); err != nil {
		s.fail(c, err)
		return
	}
	id, _ := auth.FromContext(c.Request.Context())
	client.CreatedAt = time.Now().UTC()
	client.ID, client.OwnerID, client.Public, client.Scopes = rand.Text(), id.User.ID, in.Public, supportedScopes
	secret := ""
	if !client.Public {
		secret = rand.Text() + rand.Text()
		client.SecretHash = digest(secret)
	}
	if err := s.store.CreateOAuthClient(c.Request.Context(), client); err != nil {
		s.fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, gin.H{"client": viewClient(client), "client_secret": secret})
}

func (s *Server) ownedClient(c *gin.Context) (store.OAuthClient, bool) {
	client, err := s.store.OAuthClientByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		s.fail(c, err)
		return store.OAuthClient{}, false
	}
	id, _ := auth.FromContext(c.Request.Context())
	if id.Role != store.RoleAdmin && client.OwnerID != id.User.ID {
		c.Status(http.StatusForbidden)
		return store.OAuthClient{}, false
	}
	return client, true
}

func (s *Server) apiUpdateClient(c *gin.Context) {
	client, ok := s.ownedClient(c)
	if !ok {
		return
	}
	if client.Dynamic {
		c.Status(http.StatusForbidden)
		return
	}
	var in clientInput
	if err := bindJSON(c, &in); err != nil {
		s.fail(c, err)
		return
	}
	columns, err := in.apply(&client)
	if err != nil {
		s.fail(c, err)
		return
	}
	if len(columns) > 0 {
		ctx := c.Request.Context()
		if err := s.store.UpdateOAuthClient(ctx, client, columns); err != nil {
			s.fail(c, err)
			return
		}
		client, err = s.store.OAuthClientByID(ctx, client.ID)
		if err != nil {
			s.fail(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, viewClient(client))
}

func (s *Server) apiClientSecrets(c *gin.Context) {
	client, ok := s.ownedClient(c)
	if !ok {
		return
	}
	secrets, err := s.store.ListOAuthClientSecrets(c.Request.Context(), client.ID)
	if err != nil {
		s.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"secrets": secrets})
}

func (s *Server) apiAddClientSecret(c *gin.Context) {
	client, ok := s.ownedClient(c)
	if !ok {
		return
	}
	if client.Public {
		s.fail(c, fmt.Errorf("%w: public clients have no secret", errBadRequest))
		return
	}
	secret := rand.Text() + rand.Text()
	if err := s.store.AddOAuthClientSecret(c.Request.Context(), client.ID, digest(secret)); err != nil {
		s.fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, gin.H{"client": viewClient(client), "client_secret": secret})
}

func (s *Server) apiDeleteClientSecret(c *gin.Context) {
	client, ok := s.ownedClient(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("secret"), 10, 64)
	if err != nil || id == 0 {
		s.fail(c, fmt.Errorf("%w: invalid secret id", errBadRequest))
		return
	}
	if err := s.store.DeleteOAuthClientSecret(c.Request.Context(), client.ID, uint(id)); err != nil {
		s.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) apiDeleteClient(c *gin.Context) {
	client, ok := s.ownedClient(c)
	if !ok {
		return
	}
	if err := s.store.DisableOAuthClient(c.Request.Context(), client.ID); err != nil {
		s.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) clientLogo(c *gin.Context) {
	client, err := s.store.OAuthClientByID(c.Request.Context(), c.Param("id"))
	if err != nil || len(client.Logo) == 0 {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, client.LogoType, client.Logo)
}

func (s *Server) apiGrants(c *gin.Context) {
	id, _ := auth.FromContext(c.Request.Context())
	grants, err := s.store.ListOAuthGrants(c.Request.Context(), id.User.ID)
	if err != nil {
		s.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"grants": grants})
}

func (s *Server) apiRevokeGrant(c *gin.Context) {
	id, _ := auth.FromContext(c.Request.Context())
	if err := s.store.RevokeOAuthGrant(c.Request.Context(), id.User.ID, c.Param("id")); err != nil {
		s.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
