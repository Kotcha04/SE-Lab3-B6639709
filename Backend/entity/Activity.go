package entity

import "gorm.io/gorm"


type Activity struct {
	gorm.Model
	Name        string `json:"name"`
	Place       string `json:"place"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}