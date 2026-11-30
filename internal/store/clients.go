package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
)

func (s *Store) migrateOpenIDClients(ctx context.Context) error {
	return s.Transaction(ctx, func(tx *Store) error {
		var clients []OAuthClient
		if err := tx.db.WithContext(ctx).Select("id", "scopes").Where("dynamic = ?", false).Find(&clients).Error; err != nil {
			return queryErr("load clients for OpenID migration", err)
		}
		for _, client := range clients {
			if slices.Contains(client.Scopes, "openid") {
				continue
			}
			scopes, err := json.Marshal(append(client.Scopes, "openid"))
			if err != nil {
				return fmt.Errorf("encode OpenID scopes: %w", err)
			}
			if err := tx.db.WithContext(ctx).Model(&OAuthClient{}).Where("id = ?", client.ID).Update("scopes", string(scopes)).Error; err != nil {
				return queryErr("enable OpenID scope", err)
			}
		}
		return nil
	})
}

// CreateOAuthClient registers an application and its first secret, if any.
func (s *Store) CreateOAuthClient(ctx context.Context, client OAuthClient) error {
	return s.Transaction(ctx, func(tx *Store) error {
		if err := tx.db.WithContext(ctx).Create(&client).Error; err != nil {
			return fmt.Errorf("create oauth client: %w", err)
		}
		if client.SecretHash == "" {
			return nil
		}
		secret := OAuthClientSecret{ClientID: client.ID, Hash: client.SecretHash, CreatedAt: client.CreatedAt}
		return queryErr("create client secret", tx.db.WithContext(ctx).Create(&secret).Error)
	})
}

// OAuthClientByID loads an enabled application.
func (s *Store) OAuthClientByID(ctx context.Context, id string) (OAuthClient, error) {
	var client OAuthClient
	err := s.db.WithContext(ctx).First(&client, "id = ? AND disabled = ? AND dynamic = ?", id, false, false).Error
	return client, queryErr("load oauth client", err)
}

// ListOAuthClients lists active applications without exposing secrets.
func (s *Store) ListOAuthClients(ctx context.Context) ([]OAuthClient, error) {
	clients := []OAuthClient{}
	err := s.db.WithContext(ctx).Where("disabled = ? AND dynamic = ?", false, false).Order("created_at DESC").Find(&clients).Error
	return clients, queryErr("list oauth clients", err)
}

// DisableOAuthClient immediately invalidates an application's codes and tokens.
func (s *Store) DisableOAuthClient(ctx context.Context, id string) error {
	return s.mustAffect(ctx, s.db.WithContext(ctx).Model(&OAuthClient{}).Where("id = ? AND disabled = ?", id, false).Update("disabled", true), "disable client")
}

// ListOAuthGrants lists the user's authorizations.
func (s *Store) ListOAuthGrants(ctx context.Context, userID uint) ([]OAuthGrant, error) {
	grants := []OAuthGrant{}
	err := s.db.WithContext(ctx).Where("user_id = ? AND revoked = ?", userID, false).Order("created_at DESC").Find(&grants).Error
	return grants, queryErr("list grants", err)
}

// RevokeOAuthGrant revokes a user's own authorization and all its tokens.
func (s *Store) RevokeOAuthGrant(ctx context.Context, userID uint, id string) error {
	return s.Transaction(ctx, func(tx *Store) error {
		var grant OAuthGrant
		if err := tx.db.WithContext(ctx).First(&grant, "id = ? AND user_id = ?", id, userID).Error; err != nil {
			return queryErr("find user grant", err)
		}
		return tx.revokeGrant(ctx, grant.ID)
	})
}

// UpdateOAuthClient updates editable application metadata without changing credentials.
func (s *Store) UpdateOAuthClient(ctx context.Context, client OAuthClient) error {
	redirects, err := json.Marshal(client.RedirectURIs)
	if err != nil {
		return fmt.Errorf("encode callbacks: %w", err)
	}
	return s.mustAffect(ctx, s.db.WithContext(ctx).Model(&OAuthClient{}).Where("id = ? AND disabled = ?", client.ID, false).Updates(map[string]any{"name": client.Name, "homepage": client.Homepage, "redirect_uris": string(redirects), "logo": client.Logo, "logo_type": client.LogoType}), "update client")
}

func (s *Store) validateOAuthRedirect(ctx context.Context, clientID, redirect string) error {
	client, err := s.AuthorizationClientByID(ctx, clientID)
	if err != nil {
		return err
	}
	if !slices.Contains(client.RedirectURIs, redirect) {
		return ErrInvalidGrant
	}
	return nil
}
