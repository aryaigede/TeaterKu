package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/aryaigede/TeaterKu/app/model"
)

// GenreRepository adalah akses data genre.
type GenreRepository interface {
	EnsureIndexes(ctx context.Context) error
	// EnsureExists menambah genre bila namanya belum ada. Hasilnya true hanya
	// bila genre baru benar-benar dibuat.
	EnsureExists(ctx context.Context, name string) (bool, error)
	FindByID(ctx context.Context, id string) (model.Genre, error)
}

// genreDocument adalah bentuk genre di koleksi genres.
type genreDocument struct {
	ID        bson.ObjectID `bson:"_id"`
	Name      string        `bson:"name"`
	CreatedAt time.Time     `bson:"created_at"`
}

func (d genreDocument) toModel() model.Genre {
	return model.Genre{ID: d.ID.Hex(), Name: d.Name, CreatedAt: d.CreatedAt}
}

type genreRepository struct {
	collection *mongo.Collection
}

func NewGenreRepository(db *mongo.Database) GenreRepository {
	return &genreRepository{collection: db.Collection("genres")}
}

func (r *genreRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "name", Value: 1}},
		Options: options.Index().SetName("name_unique").SetUnique(true).SetCollation(ignoreCase()),
	})
	if err != nil {
		return fmt.Errorf("membuat index genres: %w", err)
	}
	return nil
}

// EnsureExists memakai satu upsert, bukan mencari dulu lalu menyimpan. Saat
// dokumen baru dibuat, name diambil dari filter.
func (r *genreRepository) EnsureExists(ctx context.Context, name string) (bool, error) {
	result, err := r.collection.UpdateOne(ctx,
		bson.D{{Key: "name", Value: name}},
		bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "created_at", Value: now()}}}},
		options.UpdateOne().SetUpsert(true).SetCollation(ignoreCase()),
	)
	if mongo.IsDuplicateKeyError(err) {
		// Proses lain menyimpan nama yang sama pada saat bersamaan.
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("menyimpan genre %q: %w", name, err)
	}
	return result.UpsertedCount == 1, nil
}

func (r *genreRepository) FindByID(ctx context.Context, id string) (model.Genre, error) {
	genreID, err := parseID(id)
	if err != nil {
		return model.Genre{}, err
	}

	var document genreDocument
	if err := r.collection.FindOne(ctx, bson.D{{Key: "_id", Value: genreID}}).Decode(&document); err != nil {
		return model.Genre{}, translateError("mencari genre", err)
	}
	return document.toModel(), nil
}
