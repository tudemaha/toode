package utils

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ReorderByIDs(col *mongo.Collection, ids []string) error {
	now := time.Now()
	for i, id := range ids {
		bsonID, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return err
		}
		if _, err := col.UpdateByID(context.TODO(), bsonID, bson.M{
			"$set": bson.M{"order": i, "updated_at": now},
		}); err != nil {
			return err
		}
	}
	return nil
}
