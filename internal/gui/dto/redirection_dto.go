package dto

import "time"

type CreateRedirection struct {
	Title        string
	Shorten      string
	URL          string
	CollectionID *string
	IsActive     bool
	IsShow       bool
}

type RedirectionData struct {
	ID             string
	Title          string
	Shorten        string
	URL            string
	AccessCount    uint
	CollectionID   string
	Order          int
	IsActive       bool
	IsShow         bool
	CreatedAt      time.Time
	UpdatedAt      *time.Time
	LastAccessedAt *time.Time
}
