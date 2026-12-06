package httpserver

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedactAPIQuery(t *testing.T) {
	for target, want := range map[string]string{
		"/api/v1/createImages?album=secret&caption=x": "/api/v1/createImages?[redacted]",
		"/api/v1/createImages":                        "/api/v1/createImages",
		"/images/abc?size=2":                          "/images/abc?size=2",
	} {
		r := httptest.NewRequest("POST", target, nil)
		require.Equal(t, want, redactAPIQuery(r, r.RequestURI), target)
	}
}
