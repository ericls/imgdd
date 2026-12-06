package domainmodels

import (
	"slices"
	"time"
)

// APIKeyScope limits what an API key can do.
type APIKeyScope string

const (
	// APIKeyScopeFull allows every API intention.
	APIKeyScopeFull APIKeyScope = "full"
	// APIKeyScopeUpload allows only uploading: creating images and albums,
	// and uploading into albums created with the same key (see
	// Album.CanBeUploadedToWith). It cannot list albums, so a leaked key does
	// not reveal the owner's album links, and it cannot add to or change any
	// other album.
	APIKeyScopeUpload APIKeyScope = "upload"
)

// apiKeyUploadIntentions are the intentions an upload-only key may call.
var apiKeyUploadIntentions = []string{"createImages", "createAlbum"}

// Valid reports whether s is a known scope.
func (s APIKeyScope) Valid() bool {
	return s == APIKeyScopeFull || s == APIKeyScopeUpload
}

// Allows reports whether a key with this scope may call the API intention,
// such as "createImages".
func (s APIKeyScope) Allows(intention string) bool {
	switch s {
	case APIKeyScopeFull:
		return true
	case APIKeyScopeUpload:
		return slices.Contains(apiKeyUploadIntentions, intention)
	}
	return false
}

// UploadIntentions lists the intentions an upload-only key may call.
func UploadIntentions() []string {
	return slices.Clone(apiKeyUploadIntentions)
}

// Bounds for how long an uploaded image may live, in seconds, when an
// expiry is given: by the createImages expires_in field or by an API key's
// default.
const (
	ImageMinExpiresInSeconds = 60
	ImageMaxExpiresInSeconds = 365 * 24 * 60 * 60
)

// Bounds for how long an API key may live, in seconds, when it expires.
const (
	APIKeyMinExpiresInSeconds = 60 * 60
	APIKeyMaxExpiresInSeconds = 365 * 24 * 60 * 60
)

// APIKey is a credential that lets an organization user call the HTTP API
// (e.g. /api/v1/createImages) without a browser session. The secret itself is
// never stored; only its hash and a short, displayable prefix are kept.
type APIKey struct {
	Id                 string
	OrganizationUserId string
	Name               string
	KeyPrefix          string
	Scope              APIKeyScope
	// ExpiresAt is when the key stops working; nil if it never expires.
	ExpiresAt *time.Time
	// ImageExpiresInSeconds is how long images uploaded with the key live
	// when the upload does not say; nil to keep them.
	ImageExpiresInSeconds *int
	LastUsedAt            *time.Time
	RevokedAt             *time.Time
	CreatedAt             time.Time
}

// IsExpiredAt reports whether the key has expired at t.
func (k *APIKey) IsExpiredAt(t time.Time) bool {
	return k.ExpiresAt != nil && !t.Before(*k.ExpiresAt)
}

// APIKeyOptions are the settings of a new API key beyond its name.
type APIKeyOptions struct {
	// Scope defaults to APIKeyScopeFull.
	Scope APIKeyScope
	// ExpiresInSeconds, if set, makes the key expire that long after it is
	// created, within APIKeyMin/MaxExpiresInSeconds.
	ExpiresInSeconds *int
	// ImageExpiresInSeconds, if set, is the default lifetime of images
	// uploaded with the key, within ImageMin/MaxExpiresInSeconds.
	ImageExpiresInSeconds *int
}
