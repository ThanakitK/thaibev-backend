package repositories

import (
	"backend/core/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type infoRepo struct {
	db         *mongo.Database
	collection string
}

func NewInfoRepository(db *mongo.Database, collection string) InfoRepository {
	return infoRepo{db: db, collection: collection}
}

func (r infoRepo) Create(payload models.RepoCreateInfoModel) (result models.RepoInfoModel, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var last models.RepoCreateInfoModel
	opts := options.FindOne().SetSort(bson.D{{Key: "id", Value: -1}})
	_ = r.db.Collection(r.collection).FindOne(ctx, bson.D{}, opts).Decode(&last)

	if last.Id != 0 {
		payload.Id = last.Id + 1
	} else {
		payload.Id = 1
	}

	_, err = r.db.Collection(r.collection).InsertOne(ctx, payload)
	if err != nil {
		return result, err
	}

	err = r.db.Collection(r.collection).FindOne(ctx, bson.M{"id": payload.Id}).Decode(&result)
	return result, nil
}

func (r infoRepo) Gets() (result []models.RepoInfoModel, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cursor, err := r.db.Collection(r.collection).Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &result); err != nil {
		return nil, err
	}

	return result, nil
}
