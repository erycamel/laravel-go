package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/welcome"
	"app/handlers/items"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/items", items.Index).Name("items.index")
    route.Post("/items", items.Store).Name("items.store")
    route.Put("/items/{item}", items.Update).Name("items.update")
    route.Delete("/items/{item}", items.Destroy).Name("items.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
