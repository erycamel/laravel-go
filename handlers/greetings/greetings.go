package greetings

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.Text("Hello, " + r.PathValue("name") + "!")
}
