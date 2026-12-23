package models

import (
	"time"

	"go.laravel.com/model"
)

type Task struct {
	model.Model

	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
