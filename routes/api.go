package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// route.Get("/monitors", monitors.APIIndex).Name("api.monitors.index")
	// route.Post("/monitors", monitors.APIStore).Name("api.monitors.store")
	// route.Get("/monitors/{monitor}", monitors.APIShow).Name("api.monitors.show")
	// route.Patch("/monitors/{monitor}", monitors.APIUpdate).Name("api.monitors.update")
	// route.Delete("/monitors/{monitor}", monitors.APIDestroy).Name("api.monitors.destroy")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
