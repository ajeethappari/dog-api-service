package repository

import (
	"context"
	"errors"
	"regexp"
	"time"

	"dog-api-service/internal/logger"
	"dog-api-service/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DogRepository interface {
	List(ctx context.Context, name string) ([]model.DogRecord, error)
	ListPage(ctx context.Context, name, search string, offset, limit int64) ([]model.DogRecord, int64, error)
	Create(ctx context.Context, dog model.DogRecord) (model.DogRecord, error)
	UpdateByName(ctx context.Context, name string, dog model.DogRecord) (model.DogRecord, error)
	DeleteByName(ctx context.Context, name string) error
}

var dogNameCollation = &options.Collation{Locale: "en", Strength: 2}

func (r *Repository) List(ctx context.Context, name string) ([]model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerRepository, "List")
	filter := bson.D{}
	findOptions := options.Find().SetSort(bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}})
	if name != "" {
		filter = bson.D{{Key: "name", Value: name}}
		findOptions.SetCollation(dogNameCollation)
	}
	dogs, err := r.find(ctx, filter, findOptions)
	if err != nil {
		log.Error("failed to list dogs", "error", err)
		return nil, err
	}
	log.Info("dogs queried successfully", "count", len(dogs))
	return dogs, nil
}

func (r *Repository) find(ctx context.Context, filter bson.D, findOptions *options.FindOptionsBuilder) ([]model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerRepository, "find")
	log.DebugContext(ctx, "querying dog documents")

	cursor, err := r.repo.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}
	var docs []model.DogDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}
	dogs := make([]model.DogRecord, 0, len(docs))
	for _, doc := range docs {
		dogs = append(dogs, doc.Record())
	}
	log.DebugContext(ctx, "dog documents loaded", "count", len(dogs))
	return dogs, nil
}

func (r *Repository) ListPage(ctx context.Context, name, search string, offset, limit int64) ([]model.DogRecord, int64, error) {
	log := logger.GetLogger(ctx, logger.LayerRepository, "ListPage")
	filter := bson.D{}
	if name != "" {
		filter = append(filter, bson.E{Key: "name", Value: name})
	}
	if search != "" {
		pattern := bson.Regex{Pattern: regexp.QuoteMeta(search), Options: "i"}
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "name", Value: pattern}},
			bson.D{{Key: "subBreeds", Value: pattern}},
		}})
	}
	total, err := r.repo.CountDocuments(ctx, filter, options.Count().SetCollation(dogNameCollation))
	if err != nil {
		log.Error("failed to count matching dogs", "error", err)
		return nil, 0, err
	}
	findOptions := options.Find().SetCollation(dogNameCollation).
		SetSort(bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip(offset).SetLimit(limit)
	dogs, err := r.find(ctx, filter, findOptions)
	if err != nil {
		log.Error("failed to retrieve dog page", "error", err)
		return nil, 0, err
	}
	log.Info("dog page queried successfully", "count", len(dogs), "total", total)
	return dogs, total, nil
}

func (r *Repository) Create(ctx context.Context, dog model.DogRecord) (model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerRepository, "Create")
	now := time.Now().UTC()
	doc := model.DogDocument{
		ID:        bson.NewObjectID(),
		Name:      dog.Name,
		SubBreeds: dog.SubBreeds,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_, err := r.repo.InsertOne(ctx, doc)
	if mongo.IsDuplicateKeyError(err) {
		log.Error("dog name already exists", "error", err)
		return model.DogRecord{}, model.ErrDogNameTaken
	}
	if err != nil {
		log.Error("failed to create dog document", "error", err)
		return model.DogRecord{}, err
	}
	record := doc.Record()
	log.Info("dog document created successfully", "dog_id", record.ID)
	return record, nil
}

func (r *Repository) UpdateByName(ctx context.Context, name string, dog model.DogRecord) (model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerRepository, "UpdateByName")
	filter := bson.M{"name": name}
	var doc model.DogDocument
	fields := bson.M{
		"name":      dog.Name,
		"subBreeds": dog.SubBreeds,
		"updatedAt": time.Now().UTC(),
	}
	opts := options.FindOneAndUpdate().SetCollation(dogNameCollation).SetReturnDocument(options.After)
	err := r.repo.FindOneAndUpdate(ctx, filter, bson.M{"$set": fields}, opts).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		log.Error("dog to update was not found", "error", err)
		return model.DogRecord{}, model.ErrDogNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		log.Error("updated dog name already exists", "error", err)
		return model.DogRecord{}, model.ErrDogNameTaken
	}
	if err != nil {
		log.Error("failed to update dog document", "error", err)
		return model.DogRecord{}, err
	}
	record := doc.Record()
	log.Info("dog document updated successfully", "dog_id", record.ID)
	return record, nil
}

func (r *Repository) DeleteByName(ctx context.Context, name string) error {
	log := logger.GetLogger(ctx, logger.LayerRepository, "DeleteByName")
	filter := bson.M{"name": name}
	result, err := r.repo.DeleteOne(ctx, filter, options.DeleteOne().SetCollation(dogNameCollation))
	if err != nil {
		log.Error("failed to delete dog document", "error", err)
		return err
	}
	if result.DeletedCount == 0 {
		log.Error("dog to delete was not found")
		return model.ErrDogNotFound
	}
	log.Info("dog document deleted successfully", "deleted_count", result.DeletedCount)
	return nil
}
