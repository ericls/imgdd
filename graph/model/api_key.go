package model

import (
	"time"

	"github.com/ericls/imgdd/domainmodels"
)

type APIKey struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	KeyPrefix      string      `json:"keyPrefix"`
	Scope          APIKeyScope `json:"scope"`
	ExpiresAt      *time.Time  `json:"expiresAt,omitempty"`
	ImageExpiresIn *int        `json:"imageExpiresIn,omitempty"`
	CreatedAt      time.Time   `json:"createdAt"`
	LastUsedAt     *time.Time  `json:"lastUsedAt,omitempty"`
}

func FromDomainAPIKey(k *domainmodels.APIKey) *APIKey {
	if k == nil {
		return nil
	}
	return &APIKey{
		ID:             k.Id,
		Name:           k.Name,
		KeyPrefix:      k.KeyPrefix,
		Scope:          APIKeyScopeFromDomain(k.Scope),
		ExpiresAt:      k.ExpiresAt,
		ImageExpiresIn: k.ImageExpiresInSeconds,
		CreatedAt:      k.CreatedAt,
		LastUsedAt:     k.LastUsedAt,
	}
}

func APIKeyScopeFromDomain(s domainmodels.APIKeyScope) APIKeyScope {
	if s == domainmodels.APIKeyScopeUpload {
		return APIKeyScopeUpload
	}
	return APIKeyScopeFull
}

func (s APIKeyScope) ToDomain() domainmodels.APIKeyScope {
	if s == APIKeyScopeUpload {
		return domainmodels.APIKeyScopeUpload
	}
	return domainmodels.APIKeyScopeFull
}
