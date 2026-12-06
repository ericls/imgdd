package identity

import (
	"strings"
	"testing"
	"time"

	. "github.com/ericls/imgdd/db/.gen/imgdd/public/table"
	. "github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"

	"github.com/ericls/imgdd/db"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/test_support"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyLifecycle(t *testing.T) {
	dbConfig := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConfig)
	repo := NewDBIdentityRepo(db.GetConnection(dbConfig))

	userBySecret := func(secret string) *dm.OrganizationUser {
		orgUser, _ := repo.AuthenticateAPIKey(secret)
		return orgUser
	}
	owner, err := repo.CreateUserWithOrganization("keys@home.arpa", "keys", "pw")
	require.NoError(t, err)
	other, err := repo.CreateUserWithOrganization("other@home.arpa", "other", "pw")
	require.NoError(t, err)

	_, _, err = repo.CreateAPIKey(owner.Id, "   ")
	require.ErrorIs(t, err, ErrAPIKeyNameInvalid)
	_, _, err = repo.CreateAPIKey(owner.Id, strings.Repeat("x", APIKeyMaxNameLength+1))
	require.ErrorIs(t, err, ErrAPIKeyNameInvalid)

	key, secret, err := repo.CreateAPIKey(owner.Id, " ci ")
	require.NoError(t, err)
	require.Equal(t, "ci", key.Name)
	require.True(t, strings.HasPrefix(secret, APIKeySecretPrefix))
	require.True(t, strings.HasPrefix(secret, key.KeyPrefix))
	require.Less(t, len(key.KeyPrefix), len(secret))
	require.Nil(t, key.LastUsedAt)
	require.Equal(t, dm.APIKeyScopeFull, key.Scope)
	require.Nil(t, key.ExpiresAt)
	require.Nil(t, key.ImageExpiresInSeconds)

	resolved := userBySecret(secret)
	require.NotNil(t, resolved)
	require.Equal(t, owner.Id, resolved.Id)
	require.Equal(t, owner.User.Email, resolved.User.Email)

	keys, err := repo.ListAPIKeys(owner.Id)
	require.NoError(t, err)
	require.Len(t, keys, 1)
	require.NotNil(t, keys[0].LastUsedAt)

	require.Nil(t, userBySecret(secret+"x"))
	require.Nil(t, userBySecret("not-a-key"))

	// Another user can neither see nor revoke the key.
	otherKeys, err := repo.ListAPIKeys(other.Id)
	require.NoError(t, err)
	require.Empty(t, otherKeys)
	require.ErrorIs(t, repo.RevokeAPIKey(other.Id, key.Id), ErrAPIKeyNotFound)
	require.NotNil(t, userBySecret(secret))

	require.NoError(t, repo.RevokeAPIKey(owner.Id, key.Id))
	require.Nil(t, userBySecret(secret))
	require.ErrorIs(t, repo.RevokeAPIKey(owner.Id, key.Id), ErrAPIKeyNotFound)
	require.ErrorIs(t, repo.RevokeAPIKey(owner.Id, "not-a-uuid"), ErrAPIKeyNotFound)
	keys, err = repo.ListAPIKeys(owner.Id)
	require.NoError(t, err)
	require.Empty(t, keys)
}

func TestAPIKeyOptions(t *testing.T) {
	dbConfig := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConfig)
	repo := NewDBIdentityRepo(db.GetConnection(dbConfig))
	owner, err := repo.CreateUserWithOrganization("scoped@home.arpa", "scoped", "pw")
	require.NoError(t, err)
	seconds := func(n int) *int { return &n }

	for _, opts := range []dm.APIKeyOptions{
		{Scope: "admin"},
		{ExpiresInSeconds: seconds(dm.APIKeyMinExpiresInSeconds - 1)},
		{ExpiresInSeconds: seconds(dm.APIKeyMaxExpiresInSeconds + 1)},
		{ImageExpiresInSeconds: seconds(dm.ImageMinExpiresInSeconds - 1)},
		{ImageExpiresInSeconds: seconds(dm.ImageMaxExpiresInSeconds + 1)},
	} {
		_, _, err := repo.CreateAPIKeyWithOptions(owner.Id, "bad", opts)
		require.Error(t, err, opts)
	}

	before := time.Now()
	key, secret, err := repo.CreateAPIKeyWithOptions(owner.Id, "agent", dm.APIKeyOptions{
		Scope:                 dm.APIKeyScopeUpload,
		ExpiresInSeconds:      seconds(7 * 24 * 3600),
		ImageExpiresInSeconds: seconds(3600),
	})
	require.NoError(t, err)
	require.Equal(t, dm.APIKeyScopeUpload, key.Scope)
	require.WithinDuration(t, before.Add(7*24*time.Hour), *key.ExpiresAt, 5*time.Second)
	require.Equal(t, 3600, *key.ImageExpiresInSeconds)
	require.False(t, key.IsExpiredAt(time.Now()))

	orgUser, resolved := repo.AuthenticateAPIKey(secret)
	require.Equal(t, owner.Id, orgUser.Id)
	require.Equal(t, key.Id, resolved.Id)
	require.Equal(t, dm.APIKeyScopeUpload, resolved.Scope)
	require.Equal(t, 3600, *resolved.ImageExpiresInSeconds)

	// An expired key stops working but is still listed, so its owner sees why.
	_, err = APIKeyTable.UPDATE(APIKeyTable.ExpiresAt).
		SET(TimestampzT(time.Now().Add(-time.Second))).
		WHERE(APIKeyTable.ID.EQ(UUID(uuid.MustParse(key.Id)))).
		Exec(repo.DB)
	require.NoError(t, err)
	orgUser, resolved = repo.AuthenticateAPIKey(secret)
	require.Nil(t, orgUser)
	require.Nil(t, resolved)
	keys, err := repo.ListAPIKeys(owner.Id)
	require.NoError(t, err)
	require.Len(t, keys, 1)
	require.True(t, keys[0].IsExpiredAt(time.Now()))
}
