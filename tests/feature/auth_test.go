package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func tokenFor(token string) func(*models.User) {
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])

	return func(user *models.User) {
		user.APIToken = &hash
	}
}

func TestGuestsCannotListTasks(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/tasks").AssertUnauthorized()
}

func TestAValidTokenReachesMe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, tokenFor("password"))

	client.WithToken("password").GetJSON("/api/me").
		AssertOK().
		AssertJSONPath("email", user.Email)
}

func TestAWrongTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, tokenFor("password"))

	client.WithToken("wrong-token").GetJSON("/api/me").AssertUnauthorized()
}
