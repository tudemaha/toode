package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Redirection struct {
	ID             bson.ObjectID  `bson:"_id,omitempty"`
	Title          string         `bson:"title"`
	Shorten        string         `bson:"shorten"`
	URL            string         `bson:"url"`
	AccessCount    uint           `bson:"access_count"`
	CollectionID   *bson.ObjectID `bson:"collection_id"`
	Order          int            `bson:"order"`
	IsActive       bool           `bson:"is_active"`
	IsShow         bool           `bson:"is_show"`
	CreatedAt      time.Time      `bson:"created_at"`
	UpdatedAt      *time.Time     `bson:"updated_at"`
	LastAccessedAt *time.Time     `bson:"last_accessed_at"`
}
