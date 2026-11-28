package repository

import (
	"context"
	"time"

	"github.com/tudemaha/toode/internal/gui/model"
	"github.com/tudemaha/toode/internal/gui/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type redirectionRepositoryImpl struct {
	db *mongo.Database
}

func (rr *redirectionRepositoryImpl) CreateRedirection(data model.Redirection) error {
	_, err := rr.db.Collection("redirection").InsertOne(context.TODO(), data)
	if err != nil {
		return err
	}
	return nil
}

func (rr *redirectionRepositoryImpl) GetRedirectionByShortenURL(shortURL string) (*model.Redirection, error) {
	var redirection model.Redirection

	filter := bson.M{"shorten": shortURL, "is_active": true}
	err := rr.db.Collection("redirection").FindOne(context.TODO(), filter).Decode(&redirection)
	if err != nil {
		return nil, err
	}

	return &redirection, nil
}

func (rr *redirectionRepositoryImpl) GetRedirectionByID(id string) (*model.Redirection, error) {
	var redirection model.Redirection

	bsonID, _ := bson.ObjectIDFromHex(id)
	filter := bson.M{"_id": bsonID}
	err := rr.db.Collection("redirection").FindOne(context.TODO(), filter).Decode(&redirection)
	if err != nil {
		return nil, err
	}

	return &redirection, nil
}

func (rr *redirectionRepositoryImpl) GetRedirections(collectionID *string, isShow *bool) (*[]model.Redirection, error) {
	var redirections []model.Redirection

	filter := bson.M{}
	if collectionID != nil {
		if *collectionID == "" {
			filter["collection_id"] = nil
		} else {
			bsonCollectionID, _ := bson.ObjectIDFromHex(*collectionID)
			filter["collection_id"] = bsonCollectionID
		}
	}
	if isShow != nil {
		filter["is_show"] = *isShow
	}

	opts := options.Find().SetSort(bson.D{{Key: "order", Value: 1}, {Key: "created_at", Value: 1}})
	cursor, err := rr.db.Collection("redirection").Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}

	if err := cursor.All(context.TODO(), &redirections); err != nil {
		return nil, err
	}

	return &redirections, nil
}

func (rr *redirectionRepositoryImpl) IncreaseAccessCount(shortURL string) error {
	filter := bson.M{"shorten": shortURL, "is_active": true}
	update := bson.M{"$inc": bson.M{"access_count": 1}, "$set": bson.M{"last_accessed_at": time.Now()}}
	_, err := rr.db.Collection("redirection").UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return err
	}

	return nil
}

func (rr *redirectionRepositoryImpl) UpdateRedirection(data model.Redirection) error {
	_, err := rr.db.Collection("redirection").UpdateByID(context.TODO(), data.ID, bson.M{"$set": data})
	if err != nil {
		return err
	}

	return nil
}

func (rr *redirectionRepositoryImpl) ReorderRedirections(ids []string) error {
	return utils.ReorderByIDs(rr.db.Collection("redirection"), ids)
}

func (rr *redirectionRepositoryImpl) DeleteRedirectionByID(redirectionID string) error {
	bsonID, _ := bson.ObjectIDFromHex(redirectionID)
	filter := bson.M{"_id": bsonID}
	_, err := rr.db.Collection("redirection").DeleteOne(context.TODO(), filter)
	if err != nil {
		return err
	}

	return nil
}

func (rr *redirectionRepositoryImpl) DeleteRedirectionByCollectionID(collectionId string) error {
	bsonCollectionID, _ := bson.ObjectIDFromHex(collectionId)
	filter := bson.M{"collection_id": bsonCollectionID}
	_, err := rr.db.Collection("redirection").DeleteMany(context.TODO(), filter)
	if err != nil {
		return err
	}

	return nil
}

func NewRedirectionRepo(db *mongo.Database) RedirectionRepository {
	return &redirectionRepositoryImpl{db: db}
}
