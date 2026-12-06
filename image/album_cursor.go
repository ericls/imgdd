package image

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ErrInvalidAlbumCursor means a cursor was not one EncodeAlbumCursor made.
var ErrInvalidAlbumCursor = errors.New("invalid album cursor")

// EncodeAlbumCursor turns a place in ListAlbums' order into an opaque string
// for clients to send back.
func EncodeAlbumCursor(c AlbumCursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.Id))
}

// DecodeAlbumCursor reads a cursor made by EncodeAlbumCursor.
func DecodeAlbumCursor(s string) (*AlbumCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrInvalidAlbumCursor
	}
	at, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return nil, ErrInvalidAlbumCursor
	}
	createdAt, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, ErrInvalidAlbumCursor
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrInvalidAlbumCursor
	}
	return &AlbumCursor{CreatedAt: createdAt, Id: id}, nil
}
