package models

import "time"

type Item struct {
    ID        int64     `json:"id"`
    Name      string    `json:"name"`
    Quantity  int       `json:"quantity" db:",default"`
    IsChecked bool      `json:"is_checked" db:",default"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}