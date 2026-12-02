package repository

import "go.mongodb.org/mongo-driver/v2/mongo"

type Repository struct{
	repo *mongo.Collection
}

func New (mongodb *mongo.Database) *Repository{
	return &Repository{repo: mongodb.Collection("dogs")}
}
