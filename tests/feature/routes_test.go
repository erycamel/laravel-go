package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHelloRouteSaysHelloWorld(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/hello").AssertOK().AssertSee("Hello World")
}

func TestTheGreetRouteUsesTheName(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/greet/Ada").AssertOK().AssertSee("Hello, Ada!")
}

func TestAnUnknownRouteIsA404(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/nope").AssertNotFound()
}
