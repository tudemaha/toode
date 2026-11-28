package repository

import "github.com/tudemaha/toode/internal/gui/model"

type RedirectionRepository interface {
	CreateRedirection(data model.Redirection) error
	GetRedirectionByShortenURL(shortURL string) (*model.Redirection, error)
	GetRedirectionByID(id string) (*model.Redirection, error)
	GetRedirections(collectionID *string, isShow *bool) (*[]model.Redirection, error)
	IncreaseAccessCount(shortURL string) error
	UpdateRedirection(data model.Redirection) error
	ReorderRedirections(ids []string) error
	DeleteRedirectionByID(redirectionID string) error
	DeleteRedirectionByCollectionID(collectionId string) error
}
