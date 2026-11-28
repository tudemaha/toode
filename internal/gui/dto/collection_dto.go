package dto

import (
	"time"
)

type CreateCollection struct {
	Name   string
	IsShow bool
}

type CollectionData struct {
	ID        string
	Name      string
	Order     int
	IsShow    bool
	CreatedAt time.Time
	UpdatedAt *time.Time
}
