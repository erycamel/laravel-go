package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func authenticatedClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	token := "test-token"
	sum := sha256.Sum256([]byte(token))
	hashed := hex.EncodeToString(sum[:])

	client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.APIToken = &hashed
	}))

	return client.WithToken(token)
}
