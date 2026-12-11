package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
)

func TestTheTaskListStartsEmpty(t *testing.T) {
	client := authenticatedClient(t)

	client.GetJSON("/api/tasks").AssertOK().AssertJSONCount("", 0)
}

func TestTheListShowsEveryTask(t *testing.T) {
	client := authenticatedClient(t)
	client.CreateMany(3, factories.Task)

	client.GetJSON("/api/tasks").AssertOK().AssertJSONCount("", 3)
}

func TestOneTaskCanBeShown(t *testing.T) {
	client := authenticatedClient(t)
	task := client.Create(factories.Task)

	client.GetJSON(fmt.Sprintf("/api/tasks/%d", task.ID)).AssertOK().AssertJSONPath("title", task.Title)
}

func TestAMissingTaskIsA404(t *testing.T) {
	client := authenticatedClient(t)

	client.GetJSON("/api/tasks/999999").AssertNotFound()
}
