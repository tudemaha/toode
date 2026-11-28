package repository

import (
	"context"

	"github.com/tudemaha/toode/internal/gui/model"
	"github.com/tudemaha/toode/internal/gui/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type collectionRepositoryImpl struct {
	db *mongo.Database
}

func (cr *collectionRepositoryImpl) CreateCollection(data model.Collection) error {
	_, err := cr.db.Collection("collection").InsertOne(context.TODO(), data)
	if err != nil {
		return err
	}
	return nil
}

func (cr *collectionRepositoryImpl) GetCollections(isActive *bool) (*[]model.Collection, error) {
	var collections []model.Collection

	filter := bson.M{}
	if isActive != nil {
		filter["is_active"] = *isActive
	}
	opts := options.Find().SetSort(bson.D{{Key: "order", Value: 1}, {Key: "created_at", Value: 1}})
	cursor, err := cr.db.Collection("collection").Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}

	if err := cursor.All(context.TODO(), &collections); err != nil {
		return nil, err
	}

	return &collections, nil
}

func (cr *collectionRepositoryImpl) GetCollectionByID(id string) (*model.Collection, error) {
	var collection model.Collection

	bsonID, _ := bson.ObjectIDFromHex(id)
	filter := bson.M{"_id": bsonID}
	err := cr.db.Collection("collection").FindOne(context.TODO(), filter).Decode(&collection)
	if err != nil {
		return nil, err
	}

	return &collection, nil
}

func (cr *collectionRepositoryImpl) UpdateCollection(data model.Collection) error {
	_, err := cr.db.Collection("collection").UpdateByID(context.TODO(), data.ID, bson.M{"$set": data})
	if err != nil {
		return err
	}

	return nil
}

func (cr *collectionRepositoryImpl) ReorderCollections(ids []string) error {
	return utils.ReorderByIDs(cr.db.Collection("collection"), ids)
}

func (cr *collectionRepositoryImpl) DeleteCollection(id string) error {
	bsonID, _ := bson.ObjectIDFromHex(id)
	filter := bson.M{"_id": bsonID}
	_, err := cr.db.Collection("collection").DeleteOne(context.TODO(), filter)
	if err != nil {
		return err
	}

	return nil
}

func NewCollectionRepo(db *mongo.Database) CollectionRepository {
	return &collectionRepositoryImpl{db: db}
}
