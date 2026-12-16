package repository

import (
	"context"
	"errors"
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
	// FindAll mengembalikan seluruh genre yang diurutkan menurut nama tanpa
	// membedakan huruf besar-kecil.
	FindAll(ctx context.Context) ([]model.Genre, error)
	// Create menambah genre baru. Implementasi MongoDB menyusul di T31b.
	Create(ctx context.Context, name string) (model.Genre, error)
	// Update mengubah nama genre. Implementasi MongoDB menyusul di T31b.
	Update(ctx context.Context, id, name string) (model.Genre, error)
	// Delete menghapus genre bila tidak lagi dipakai film. Implementasi
	// MongoDB menyusul di T31b.
	Delete(ctx context.Context, id string) error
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

// FindAll mengambil seluruh genre berurutan berdasarkan nama dengan collation
// yang sama seperti index uniknya. Hasil kosong dikembalikan sebagai slice
// non-nil agar JSON tetap [].
func (r *genreRepository) FindAll(ctx context.Context) ([]model.Genre, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}}).
		SetCollation(ignoreCase())
	cursor, err := r.collection.Find(ctx, bson.D{}, opts)
	if err != nil {
		return nil, translateError("mengambil daftar genre", err)
	}

	var documents []genreDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, translateError("membaca daftar genre", err)
	}

	genres := make([]model.Genre, 0, len(documents))
	for _, document := range documents {
		genres = append(genres, document.toModel())
	}
	return genres, nil
}

// TODO(T31b): implementasikan Create genre dan terjemahkan duplicate key ke ErrDuplicate.
func (r *genreRepository) Create(context.Context, string) (model.Genre, error) {
	return model.Genre{}, errors.New("genre repository Create belum diimplementasikan (T31b)")
}

// TODO(T31b): implementasikan Update genre dengan penyelarasan nama ke koleksi movies.
func (r *genreRepository) Update(context.Context, string, string) (model.Genre, error) {
	return model.Genre{}, errors.New("genre repository Update belum diimplementasikan (T31b)")
}

// TODO(T31b): implementasikan Delete genre dengan pengecekan pemakaian di movies.
func (r *genreRepository) Delete(context.Context, string) error {
	return errors.New("genre repository Delete belum diimplementasikan (T31b)")
}
