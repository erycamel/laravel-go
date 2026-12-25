package tasks

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewTask struct {
	Title string `json:"title"`
}

func (f *NewTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tasks)
}

func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(task)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTask]()
	if err != nil {
		return web.Fail(err)
	}

	task := models.Task{Title: form.Title}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	return web.Created(task)
}
