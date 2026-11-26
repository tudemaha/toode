package service

import (
	"time"

	"github.com/tudemaha/toode/internal/gui/dto"
	"github.com/tudemaha/toode/internal/gui/model"
	"github.com/tudemaha/toode/internal/gui/repository"
)

type collectionServiceImpl struct {
	cr repository.CollectionRepository
	rr repository.RedirectionRepository
}

func (cs *collectionServiceImpl) Create(collection dto.CreateCollection) error {
	rawCollection := model.Collection{
		Name:      collection.Name,
		IsShow:    collection.IsShow,
		CreatedAt: time.Now(),
	}
	if err := cs.cr.CreateCollection(rawCollection); err != nil {
		return err
	}

	return nil
}

func (cs *collectionServiceImpl) GetAllWithFilter(isActive *bool) (*[]dto.CollectionData, error) {
	rawCollections, err := cs.cr.GetCollections(isActive)
	if err != nil {
		return nil, err
	}

	var collections []dto.CollectionData
	if rawCollections != nil && len(*rawCollections) > 0 {
		for _, rawCollection := range *rawCollections {
			collection := dto.CollectionData{
				ID:        rawCollection.ID.Hex(),
				Name:      rawCollection.Name,
				IsShow:    rawCollection.IsShow,
				CreatedAt: rawCollection.CreatedAt,
				UpdatedAt: rawCollection.UpdatedAt,
			}
			collections = append(collections, collection)
		}
	}

	return &collections, nil
}

func (cs *collectionServiceImpl) Update(id string, collection dto.CreateCollection) error {
	rawCollection, err := cs.cr.GetCollectionByID(id)
	if err != nil {
		return err
	}

	if rawCollection != nil {
		updated := time.Now()
		rawCollection.Name = collection.Name
		rawCollection.IsShow = collection.IsShow
		rawCollection.UpdatedAt = &updated

		if err := cs.cr.UpdateCollection(*rawCollection); err != nil {
			return err
		}
	}

	return nil
}

func (cs *collectionServiceImpl) Delete(id string) error {
	if err := cs.rr.DeleteRedirectionByCollectionID(id); err != nil {
		return err
	}

	if err := cs.cr.DeleteCollection(id); err != nil {
		return err
	}

	return nil
}

func (cs *collectionServiceImpl) ToggleShow(id string, isShow bool) error {
	rawCollection, err := cs.cr.GetCollectionByID(id)
	if err != nil {
		return err
	}

	if rawCollection != nil {
		rawCollection.IsShow = isShow
		if err := cs.cr.UpdateCollection(*rawCollection); err != nil {
			return err
		}
	}

	return nil
}

func NewCollectionRepository(
	cr repository.CollectionRepository,
	rr repository.RedirectionRepository,
) CollectionService {
	return &collectionServiceImpl{cr: cr, rr: rr}
}
