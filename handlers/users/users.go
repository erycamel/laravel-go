package users

import (
	"go.laravel.com/web"

	"app/models"
)

func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}
