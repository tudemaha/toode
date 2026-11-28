package repository

import "github.com/tudemaha/toode/internal/gui/model"

type CollectionRepository interface {
	CreateCollection(data model.Collection) error
	GetCollections(isActive *bool) (*[]model.Collection, error)
	GetCollectionByID(id string) (*model.Collection, error)
	UpdateCollection(data model.Collection) error
	ReorderCollections(ids []string) error
	DeleteCollection(id string) error
}
