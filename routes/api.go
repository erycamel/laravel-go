package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/greetings"
	"app/handlers/tasks"
	"app/handlers/users"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/hello", func(*web.Request) *web.Response {
		return web.Text("Hello World")
	})

	route.Prefix("/greet").Group(func(route *routing.Router) {
		route.Get("/{name}", greetings.Show)
	})

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Get("/me", users.Me)
		route.Get("/tasks", tasks.Index)
		route.Get("/tasks/{task}", tasks.Show)
		route.Post("/tasks", tasks.Store)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
