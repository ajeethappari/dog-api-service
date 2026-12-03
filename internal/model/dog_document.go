package model

import "go.mongodb.org/mongo-driver/v2/bson"

type DogDocument struct {
	ID        bson.ObjectID `bson:"_id"`
	Name      string        `bson:"name"`
	SubBreeds []string      `bson:"subBreeds"`
}

// Record returns the shared dog record.
func (doc DogDocument) Record() DogRecord {
	return DogRecord{
		ID:        doc.ID.Hex(),
		Name:      doc.Name,
		SubBreeds: doc.SubBreeds,
	}
}
