package items

import (
    "go.laravel.com/db"
    "go.laravel.com/inertia"
    "go.laravel.com/model"
    "go.laravel.com/validation"
    "go.laravel.com/validation/rule"
    "go.laravel.com/web"

    "app/models"
)

type NewItem struct {
    Name     string `json:"name"`
    Quantity int    `json:"quantity"`
}

func (f *NewItem) Rules() validation.Rules {
    return validation.For(f,
        rule.Field(&f.Name, rule.Required, rule.Max(255)),
        rule.Field(&f.Quantity, rule.Min(1)),
    )
}

type EditItem struct {
    Name      string `json:"name"`
    Quantity  int    `json:"quantity"`
    IsChecked bool   `json:"is_checked"`
}

func (f *EditItem) Rules() validation.Rules {
    return validation.For(f,
        rule.Field(&f.Name, rule.Required, rule.Max(255)),
        rule.Field(&f.Quantity, rule.Min(1)),
    )
}

func Index(r *web.Request) *web.Response {
    items, err := model.Query[models.Item]().Latest("created_at").Get(r)
    if err != nil {
        return web.Fail(err)
    }

    return inertia.Render("Items/Index", inertia.Props{"items": items})
}

func Store(r *web.Request) *web.Response {
    form, err := r.Validate[NewItem]()
    if err != nil {
        return web.Fail(err)
    }

    item := models.Item{Name: form.Name, Quantity: form.Quantity}
    if err := model.Create(r, &item); err != nil {
        return web.Fail(err)
    }

    return web.Back()
}

func Update(r *web.Request) *web.Response {
    item, err := model.FromRoute[models.Item](r, "item")
    if err != nil {
        return web.Fail(err)
    }

    form, err := r.Validate[EditItem]()
    if err != nil {
        return web.Fail(err)
    }

    if err := model.Update(r, &item, db.Values{
        "name":       form.Name,
        "quantity":   form.Quantity,
        "is_checked": form.IsChecked,
    }); err != nil {
        return web.Fail(err)
    }

    return web.Back()
}

func Destroy(r *web.Request) *web.Response {
    item, err := model.FromRoute[models.Item](r, "item")
    if err != nil {
        return web.Fail(err)
    }

    if err := model.Delete(r, &item); err != nil {
        return web.Fail(err)
    }

    return web.Back()
}