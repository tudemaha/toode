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
	nextOrder := 0
	if existing, err := cs.cr.GetCollections(nil); err == nil && existing != nil {
		for _, c := range *existing {
			if c.Order >= nextOrder {
				nextOrder = c.Order + 1
			}
		}
	}

	rawCollection := model.Collection{
		Name:      collection.Name,
		Order:     nextOrder,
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
				Order:     rawCollection.Order,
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

func (cs *collectionServiceImpl) Reorder(ids []string) error {
	return cs.cr.ReorderCollections(ids)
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
