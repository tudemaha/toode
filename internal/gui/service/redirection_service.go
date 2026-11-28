package service

import "github.com/tudemaha/toode/internal/gui/dto"

type RedirectionService interface {
	Create(redirection dto.CreateRedirection) error
	GetAll(collectionID *string, isShow *bool) (*[]dto.RedirectionData, error)
	Update(id string, redirection dto.CreateRedirection) error
	Reorder(ids []string) error
	Delete(id string) error
	ToggleActive(id string, isActive bool) error
	ToggleShow(id string, isShow bool) error
}
