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

// deletingTimeout adalah umur tanda deleting_at. Sesudah tanda dipasang, hapus
// genre paling lama menjalankan dua operasi yang masing-masing dibatasi 10 detik
// (database/mongo.go). Tanda yang lebih tua berarti ditinggalkan server yang mati.
const deletingTimeout = time.Minute

// GenreRepository adalah akses data genre. Genre yang sedang dihapus tidak bisa
// dibaca maupun diubah, tetapi namanya belum bisa dipakai genre lain.
type GenreRepository interface {
	EnsureIndexes(ctx context.Context) error
	// EnsureExists menambah genre bila namanya belum ada. Hasilnya true hanya
	// bila genre baru benar-benar dibuat.
	EnsureExists(ctx context.Context, name string) (bool, error)
	FindByID(ctx context.Context, id string) (model.Genre, error)
	// FindAll mengembalikan seluruh genre yang diurutkan menurut nama tanpa
	// membedakan huruf besar-kecil.
	FindAll(ctx context.Context) ([]model.Genre, error)
	// Create menambah genre baru. Nama ganda (tidak peka huruf besar-kecil)
	// mengembalikan ErrDuplicate.
	Create(ctx context.Context, name string) (model.Genre, error)
	// Update mengubah nama genre. Mengembalikan ErrInvalidID, ErrNotFound, atau
	// ErrDuplicate bila nama baru sudah dipakai genre lain.
	Update(ctx context.Context, id, name string) (model.Genre, error)
	// BeginDelete menandai genre sedang dihapus. Tandanya kedaluwarsa setelah
	// satu menit, jadi genre muncul lagi kalau server mati sebelum selesai.
	BeginDelete(ctx context.Context, id string) error
	// RevertDelete membatalkan penanda hapus ketika genre ternyata masih dipakai
	// film atau pemeriksaan gagal.
	RevertDelete(ctx context.Context, id string) error
	// Delete menghapus genre yang sudah ditandai BeginDelete. Genre tanpa tanda,
	// atau yang tandanya sudah kedaluwarsa, mengembalikan ErrNotFound.
	Delete(ctx context.Context, id string) error
}

// genreDocument adalah bentuk genre di koleksi genres.
type genreDocument struct {
	ID         bson.ObjectID `bson:"_id"`
	Name       string        `bson:"name"`
	CreatedAt  time.Time     `bson:"created_at"`
	DeletingAt *time.Time    `bson:"deleting_at,omitempty"`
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
	filter, err := activeGenre(id)
	if err != nil {
		return model.Genre{}, err
	}

	var document genreDocument
	if err := r.collection.FindOne(ctx, filter).Decode(&document); err != nil {
		return model.Genre{}, translateError("mencari genre", err)
	}
	return document.toModel(), nil
}

// FindAll mengambil seluruh genre aktif berurutan berdasarkan nama dengan
// collation yang sama seperti index uniknya. Hasil kosong dikembalikan sebagai
// slice non-nil agar JSON tetap [].
func (r *genreRepository) FindAll(ctx context.Context) ([]model.Genre, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}}).
		SetCollation(ignoreCase())
	cursor, err := r.collection.Find(ctx, bson.D{notDeleting()}, opts)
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

// Create menyimpan genre baru ke koleksi genres. Index unik dengan collation
// ignoreCase menolak nama ganda walaupun berbeda huruf besar-kecil.
func (r *genreRepository) Create(ctx context.Context, name string) (model.Genre, error) {
	document := genreDocument{
		ID:        bson.NewObjectID(),
		Name:      name,
		CreatedAt: now(),
	}
	if _, err := r.collection.InsertOne(ctx, document); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return model.Genre{}, fmt.Errorf("menyimpan genre: %w", ErrDuplicate)
		}
		return model.Genre{}, translateError("menyimpan genre", err)
	}
	return document.toModel(), nil
}

// Update mengubah nama satu genre lalu mengembalikan dokumen terbarunya.
func (r *genreRepository) Update(ctx context.Context, id, name string) (model.Genre, error) {
	filter, err := activeGenre(id)
	if err != nil {
		return model.Genre{}, err
	}

	var document genreDocument
	err = r.collection.FindOneAndUpdate(
		ctx,
		filter,
		bson.D{{Key: "$set", Value: bson.D{{Key: "name", Value: name}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&document)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return model.Genre{}, fmt.Errorf("mengubah genre: %w", ErrDuplicate)
		}
		return model.Genre{}, translateError("mengubah genre", err)
	}
	return document.toModel(), nil
}

// BeginDelete mengunci satu genre untuk dihapus dengan mengisi deleting_at
// secara atomik, sehingga FindByID langsung menganggapnya tidak tersedia.
func (r *genreRepository) BeginDelete(ctx context.Context, id string) error {
	filter, err := activeGenre(id)
	if err != nil {
		return err
	}

	result, err := r.collection.UpdateOne(ctx, filter,
		bson.D{{Key: "$set", Value: bson.D{{Key: "deleting_at", Value: now()}}}})
	if err != nil {
		return translateError("memulai hapus genre", err)
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("memulai hapus genre: %w", ErrNotFound)
	}
	return nil
}

// RevertDelete menghapus penanda deleting_at bila penghapusan dibatalkan.
func (r *genreRepository) RevertDelete(ctx context.Context, id string) error {
	genreID, err := parseID(id)
	if err != nil {
		return err
	}

	if _, err := r.collection.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: genreID}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "deleting_at", Value: ""}}}},
	); err != nil {
		return translateError("mengembalikan genre", err)
	}
	return nil
}

// Delete hanya menghapus selama tandanya masih berlaku. Begitu kedaluwarsa, genre
// sudah bisa dipakai film lagi, jadi hasil pemeriksaan sebelumnya tidak sah.
func (r *genreRepository) Delete(ctx context.Context, id string) error {
	genreID, err := parseID(id)
	if err != nil {
		return err
	}

	result, err := r.collection.DeleteOne(ctx, bson.D{
		{Key: "_id", Value: genreID},
		{Key: "deleting_at", Value: bson.D{{Key: "$gte", Value: now().Add(-deletingTimeout)}}},
	})
	if err != nil {
		return translateError("menghapus genre", err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("menghapus genre: %w", ErrNotFound)
	}
	return nil
}

// activeGenre membuat filter untuk satu genre yang tidak sedang dihapus.
func activeGenre(id string) (bson.D, error) {
	genreID, err := parseID(id)
	if err != nil {
		return nil, err
	}
	return bson.D{{Key: "_id", Value: genreID}, notDeleting()}, nil
}

// notDeleting juga meloloskan genre yang tanda hapusnya sudah kedaluwarsa.
func notDeleting() bson.E {
	expired := bson.D{{Key: "$lt", Value: now().Add(-deletingTimeout)}}
	return bson.E{Key: "$or", Value: bson.A{
		bson.D{{Key: "deleting_at", Value: nil}},
		bson.D{{Key: "deleting_at", Value: expired}},
	}}
}
