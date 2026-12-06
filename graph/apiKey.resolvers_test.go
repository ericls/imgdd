package graph_test

import (
	"testing"
	"time"

	"github.com/ericls/imgdd/domainmodels"

	"github.com/99designs/gqlgen/client"
	"github.com/stretchr/testify/require"
)

type apiKeyResp struct {
	ID             string
	Name           string
	KeyPrefix      string
	Scope          string
	ExpiresAt      *string
	Expired        bool
	ImageExpiresIn *int
	LastUsedAt     *string
}

const apiKeyFields = `id name keyPrefix scope expiresAt expired imageExpiresIn lastUsedAt`

func orgUserBySecret(tc *TestContext, secret string) *domainmodels.OrganizationUser {
	orgUser, _ := tc.identityRepo.AuthenticateAPIKey(secret)
	return orgUser
}

func listAPIKeys(t *testing.T, tc *TestContext) []apiKeyResp {
	t.Helper()
	var resp struct {
		Viewer struct {
			APIKeys []apiKeyResp
		}
	}
	err := tc.client.Post(`query { viewer { apiKeys { `+apiKeyFields+` } } }`, &resp)
	require.NoError(t, err)
	return resp.Viewer.APIKeys
}

func createAPIKey(tc *TestContext, name string) (apiKeyResp, string, error) {
	return createAPIKeyWithInput(tc, map[string]any{"name": name})
}

func createAPIKeyWithInput(tc *TestContext, input map[string]any) (apiKeyResp, string, error) {
	var resp struct {
		CreateAPIKey struct {
			APIKey apiKeyResp
			Secret string
		}
	}
	err := tc.client.Post(`
	mutation($input: CreateAPIKeyInput!) {
		createAPIKey(input: $input) {
			apiKey { `+apiKeyFields+` }
			secret
		}
	}`, &resp, client.Var("input", input))
	return resp.CreateAPIKey.APIKey, resp.CreateAPIKey.Secret, err
}

func revokeAPIKey(tc *TestContext, id string) error {
	var resp struct {
		RevokeAPIKey struct{ ID string }
	}
	return tc.client.Post(`
	mutation($id: ID!) {
		revokeAPIKey(input: {id: $id}) { id }
	}`, &resp, client.Var("id", id))
}

func tAPIKeyLifecycle(t *testing.T, tc *TestContext) {
	owner := tc.forceAuthenticate()
	require.Empty(t, listAPIKeys(t, tc))

	key, secret, err := createAPIKey(tc, "ci")
	require.NoError(t, err)
	require.Equal(t, "ci", key.Name)
	require.NotEmpty(t, secret)
	require.Contains(t, secret, key.KeyPrefix)

	keys := listAPIKeys(t, tc)
	require.Len(t, keys, 1)
	require.Equal(t, key.ID, keys[0].ID)

	resolved := orgUserBySecret(tc, secret)
	require.NotNil(t, resolved)
	require.Equal(t, owner.Id, resolved.Id)

	require.NoError(t, revokeAPIKey(tc, key.ID))
	require.Empty(t, listAPIKeys(t, tc))
	require.Nil(t, orgUserBySecret(tc, secret))
	require.Error(t, revokeAPIKey(tc, key.ID))
}

func tAPIKeyInvalidName(t *testing.T, tc *TestContext) {
	tc.forceAuthenticate()
	_, _, err := createAPIKey(tc, "  ")
	require.Error(t, err)
}

func tAPIKeyCannotRevokeOthersKey(t *testing.T, tc *TestContext) {
	tc.forceAuthenticate()
	key, secret, err := createAPIKey(tc, "mine")
	require.NoError(t, err)

	tc.forceAuthenticate()
	require.Empty(t, listAPIKeys(t, tc))
	require.Error(t, revokeAPIKey(tc, key.ID))
	require.NotNil(t, orgUserBySecret(tc, secret))
}

func tAPIKeyRequiresAuthentication(t *testing.T, tc *TestContext) {
	_, _, err := createAPIKey(tc, "anon")
	require.Error(t, err)
	var resp struct{}
	err = tc.client.Post(`query { viewer { apiKeys { id } } }`, &resp)
	require.Error(t, err)
}

func tAPIKeyOptions(t *testing.T, tc *TestContext) {
	tc.forceAuthenticate()
	key, _, err := createAPIKey(tc, "default")
	require.NoError(t, err)
	require.Equal(t, "FULL", key.Scope)
	require.Nil(t, key.ExpiresAt)
	require.False(t, key.Expired)
	require.Nil(t, key.ImageExpiresIn)

	key, secret, err := createAPIKeyWithInput(tc, map[string]any{
		"name": "agent", "scope": "UPLOAD", "expiresIn": 7 * 24 * 3600, "imageExpiresIn": 86400,
	})
	require.NoError(t, err)
	require.Equal(t, "UPLOAD", key.Scope)
	require.NotNil(t, key.ExpiresAt)
	expiresAt, err := time.Parse(time.RFC3339, *key.ExpiresAt)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), expiresAt, time.Minute)
	require.False(t, key.Expired)
	require.Equal(t, 86400, *key.ImageExpiresIn)
	_, resolved := tc.identityRepo.AuthenticateAPIKey(secret)
	require.Equal(t, domainmodels.APIKeyScopeUpload, resolved.Scope)

	for _, input := range []map[string]any{
		{"name": "x", "expiresIn": 60},
		{"name": "x", "expiresIn": 400 * 24 * 3600},
		{"name": "x", "imageExpiresIn": 10},
		{"name": "x", "scope": "ADMIN"},
	} {
		_, _, err := createAPIKeyWithInput(tc, input)
		require.Error(t, err, input)
	}
	require.Len(t, listAPIKeys(t, tc), 2)
}

func TestAPIKeyResolvers(t *testing.T) {
	tc := newTestContext(t)
	tc.runTestCases(
		tAPIKeyLifecycle,
		tAPIKeyInvalidName,
		tAPIKeyCannotRevokeOthersKey,
		tAPIKeyRequiresAuthentication,
		tAPIKeyOptions,
	)
}
