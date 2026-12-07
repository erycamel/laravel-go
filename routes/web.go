package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/greeting", func(r *web.Request) *web.Response {
		return web.Text("Hello World")
	})

	// route.Get("/monitors", monitors.Index).Name("monitors.index")
	// route.Post("/monitors", monitors.StoreWeb).Name("monitors.store")
	
	// route.Get("/posts", posts.Index).Name("posts.index")
	// route.Get("/posts/{post}", posts.Show).Name("posts.show")
	// route.Post("/posts", posts.Store).Name("posts.store")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
