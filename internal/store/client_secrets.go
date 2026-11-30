package store

import (
	"context"
	"errors"
	"slices"
	"time"
)

// maxClientSecrets bounds the number of live secrets of one application.
const maxClientSecrets = 10

// ErrClientSecretRequired rejects deleting the last secret of an application.
var ErrClientSecretRequired = errors.New("client secret required")

// ErrClientSecretLimit reports that an application already holds the maximum number of secrets.
var ErrClientSecretLimit = errors.New("client secret limit reached")

// OAuthClientSecret stores the digest of one application secret.
type OAuthClientSecret struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ClientID  string    `gorm:"size:64;not null;uniqueIndex:idx_client_secret" json:"-"`
	Hash      string    `gorm:"size:64;not null;uniqueIndex:idx_client_secret" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName fixes the secret table name across database dialects.
func (OAuthClientSecret) TableName() string { return "oauth_client_secrets" }

func (s *Store) migrateOAuthClientSecrets(ctx context.Context) error {
	return s.Transaction(ctx, func(tx *Store) error {
		var clients []OAuthClient
		if err := tx.db.WithContext(ctx).Where("secret_hash <> ?", "").Find(&clients).Error; err != nil {
			return queryErr("load clients for secret migration", err)
		}
		for _, client := range clients {
			var count int64
			if err := tx.db.WithContext(ctx).Model(&OAuthClientSecret{}).Where("client_id = ?", client.ID).Count(&count).Error; err != nil {
				return queryErr("count client secrets", err)
			}
			if count == 0 {
				secret := OAuthClientSecret{ClientID: client.ID, Hash: client.SecretHash, CreatedAt: client.CreatedAt}
				if err := tx.db.WithContext(ctx).Create(&secret).Error; err != nil {
					return queryErr("move client secret", err)
				}
			}
			if err := tx.db.WithContext(ctx).Model(&OAuthClient{}).Where("id = ?", client.ID).Update("secret_hash", "").Error; err != nil {
				return queryErr("clear moved secret", err)
			}
		}
		return nil
	})
}

// ListOAuthClientSecrets lists the secrets of an application without exposing digests.
func (s *Store) ListOAuthClientSecrets(ctx context.Context, clientID string) ([]OAuthClientSecret, error) {
	secrets := []OAuthClientSecret{}
	err := s.db.WithContext(ctx).Where("client_id = ?", clientID).Order("created_at ASC, id ASC").Find(&secrets).Error
	return secrets, queryErr("list client secrets", err)
}

// AddOAuthClientSecret stores one more secret for a confidential application.
func (s *Store) AddOAuthClientSecret(ctx context.Context, clientID, hash string) error {
	return s.Transaction(ctx, func(tx *Store) error {
		var client OAuthClient
		if err := tx.db.WithContext(ctx).First(&client, "id = ? AND disabled = ? AND public = ? AND dynamic = ?", clientID, false, false, false).Error; err != nil {
			return queryErr("load client for secret", err)
		}
		var count int64
		if err := tx.db.WithContext(ctx).Model(&OAuthClientSecret{}).Where("client_id = ?", clientID).Count(&count).Error; err != nil {
			return queryErr("count client secrets", err)
		}
		if count >= maxClientSecrets {
			return ErrClientSecretLimit
		}
		secret := OAuthClientSecret{ClientID: clientID, Hash: hash, CreatedAt: time.Now().UTC()}
		return queryErr("add client secret", tx.db.WithContext(ctx).Create(&secret).Error)
	})
}

// DeleteOAuthClientSecret removes one secret and keeps at least one for the application.
func (s *Store) DeleteOAuthClientSecret(ctx context.Context, clientID string, secretID uint) error {
	return s.Transaction(ctx, func(tx *Store) error {
		secrets, err := tx.ListOAuthClientSecrets(ctx, clientID)
		if err != nil {
			return err
		}
		kept := slices.DeleteFunc(slices.Clone(secrets), func(secret OAuthClientSecret) bool { return secret.ID == secretID })
		if len(kept) == len(secrets) {
			return ErrNotFound
		}
		if len(kept) == 0 {
			return ErrClientSecretRequired
		}
		return tx.mustAffect(ctx, tx.db.WithContext(ctx).Where("id = ? AND client_id = ?", secretID, clientID).Delete(&OAuthClientSecret{}), "delete client secret")
	})
}
