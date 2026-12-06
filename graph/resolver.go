package graph

import (
	"context"
	"database/sql"
	"net/url"

	"github.com/ericls/imgdd/captcha"
	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/email"
	"github.com/ericls/imgdd/identity"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
)

//go:generate go run github.com/99designs/gqlgen generate
// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	DBConn                   *sql.DB
	IdentityRepo             identity.IdentityRepo
	StorageDefRepo           storage.StorageDefRepo
	StoredImageRepo          storage.StoredImageRepo
	ImageRepo                image.ImageRepo
	ImageRelRepo             image.ImageRelationshipRepo
	ContextUserManager       identity.ContextUserManager
	LoginFn                  func(c context.Context, userId string, organizationUserId string)
	LogoutFn                 func(c context.Context)
	ImageDomain              string
	DefaultURLFormat         domainmodels.ImageURLFormat
	IsHttps                  func(c context.Context) bool
	GetBaseURL               func(c context.Context) *url.URL
	GetEmailBackend          func(c context.Context) email.EmailBackend
	SecretKey                string
	CaptchaClient            captcha.CaptchaClient
	AllowNewUser             bool
	ImageMaxUploadBytes      int64
	GuestImageMaxUploadBytes int64
	// PublicAlbumMaxImages caps the images publicAlbum returns; 0 means
	// DefaultPublicAlbumMaxImages.
	PublicAlbumMaxImages int
	// AlbumCreateLimiter and AlbumEditLimiter limit, per organization user,
	// creating albums and changing them. The server shares them with the
	// HTTP API, so both count against one budget. Nil means no limit.
	AlbumCreateLimiter *ratelimit.RateLimiter
	AlbumEditLimiter   *ratelimit.RateLimiter
}
