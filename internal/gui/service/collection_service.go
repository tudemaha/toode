package service

import "github.com/tudemaha/toode/internal/gui/dto"

type CollectionService interface {
	Create(collection dto.CreateCollection) error
	GetAllWithFilter(isActive *bool) (*[]dto.CollectionData, error)
	Update(id string, collection dto.CreateCollection) error
	Delete(id string) error
	ToggleShow(id string, isShow bool) error
}
