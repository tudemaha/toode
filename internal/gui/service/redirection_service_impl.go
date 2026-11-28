package service

import (
	"time"

	"github.com/tudemaha/toode/internal/gui/dto"
	"github.com/tudemaha/toode/internal/gui/model"
	"github.com/tudemaha/toode/internal/gui/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type redirectionServiceImpl struct {
	rr repository.RedirectionRepository
}

func (rs *redirectionServiceImpl) Create(redirection dto.CreateRedirection) error {
	var bsonCollectionID bson.ObjectID

	if redirection.CollectionID != nil {
		bsonCollectionID, _ = bson.ObjectIDFromHex(*redirection.CollectionID)
	}

	rawRedirection := model.Redirection{
		Title:       redirection.Title,
		Shorten:     redirection.Shorten,
		URL:         redirection.URL,
		AccessCount: 0,
		IsActive:    redirection.IsActive,
		IsShow:      redirection.IsShow,
		CreatedAt:   time.Now(),
	}
	if redirection.CollectionID != nil {
		rawRedirection.CollectionID = &bsonCollectionID
	}
	if err := rs.rr.CreateRedirection(rawRedirection); err != nil {
		return err
	}

	return nil
}

func (rs *redirectionServiceImpl) GetAll(collectionID *string, isShow *bool) (*[]dto.RedirectionData, error) {
	var redirections []dto.RedirectionData

	rawRedirections, err := rs.rr.GetRedirections(collectionID, isShow)
	if err != nil {
		return nil, err
	}

	if rawRedirections != nil {
		for _, rawRedirection := range *rawRedirections {
			redirection := dto.RedirectionData{
				ID:             rawRedirection.ID.Hex(),
				Title:          rawRedirection.Title,
				Shorten:        rawRedirection.Shorten,
				URL:            rawRedirection.URL,
				AccessCount:    rawRedirection.AccessCount,
				IsActive:       rawRedirection.IsActive,
				IsShow:         rawRedirection.IsShow,
				CreatedAt:      rawRedirection.CreatedAt,
				UpdatedAt:      rawRedirection.UpdatedAt,
				LastAccessedAt: rawRedirection.LastAccessedAt,
			}
			if rawRedirection.CollectionID != nil {
				redirection.CollectionID = rawRedirection.CollectionID.Hex()
			}
			redirections = append(redirections, redirection)
		}
	}

	return &redirections, nil
}

func (rs *redirectionServiceImpl) Update(id string, redirection dto.CreateRedirection) error {
	rawRedirection, err := rs.rr.GetRedirectionByID(id)
	if err != nil {
		return err
	}

	now := time.Now()
	if rawRedirection != nil {
		rawRedirection.Title = redirection.Title
		rawRedirection.Shorten = redirection.Shorten
		rawRedirection.URL = redirection.URL
		rawRedirection.IsActive = redirection.IsActive
		rawRedirection.IsShow = redirection.IsShow
		rawRedirection.CollectionID = nil
		rawRedirection.UpdatedAt = &now

		if redirection.CollectionID != nil {
			bsonCollectionID, _ := bson.ObjectIDFromHex(*redirection.CollectionID)
			rawRedirection.CollectionID = &bsonCollectionID
		}

		if err := rs.rr.UpdateRedirection(*rawRedirection); err != nil {
			return err
		}
	}

	return nil
}

func (rs *redirectionServiceImpl) Delete(id string) error {
	if err := rs.rr.DeleteRedirectionByID(id); err != nil {
		return err
	}

	return nil
}

func (rs *redirectionServiceImpl) ToggleActive(id string, isActive bool) error {
	rawRedirection, err := rs.rr.GetRedirectionByID(id)
	if err != nil {
		return err
	}

	if rawRedirection != nil {
		rawRedirection.IsActive = isActive
		if err := rs.rr.UpdateRedirection(*rawRedirection); err != nil {
			return err
		}
	}

	return nil
}

func (rs *redirectionServiceImpl) ToggleShow(id string, isShow bool) error {
	rawRedirection, err := rs.rr.GetRedirectionByID(id)
	if err != nil {
		return err
	}

	if rawRedirection != nil {
		rawRedirection.IsShow = isShow
		if err := rs.rr.UpdateRedirection(*rawRedirection); err != nil {
			return err
		}
	}

	return nil
}

func NewRedirectionService(rr repository.RedirectionRepository) RedirectionService {
	return &redirectionServiceImpl{rr: rr}
}
