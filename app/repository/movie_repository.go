package repository

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/aryaigede/TeaterKu/app/model"
)

// MovieRepository adalah akses data film. Film yang sudah dihapus dianggap tidak
// ada oleh semua method.
type MovieRepository interface {
	EnsureIndexes(ctx context.Context) error
	// Create mengisi id dan waktu, lalu mengembalikan film yang tersimpan.
	Create(ctx context.Context, movie model.Movie) (model.Movie, error)
	FindByID(ctx context.Context, id string) (model.Movie, error)
	// FindAll mengurutkan dari film terbaru. Nilai bool bernilai true bila masih
	// ada film setelah halaman ini.
	FindAll(ctx context.Context, filter model.MovieFilter) ([]model.Movie, bool, error)
	// Update hanya menulis field yang diisi, lalu mengembalikan hasil akhirnya.
	Update(ctx context.Context, id string, changes model.MovieChanges) (model.Movie, error)
	SoftDelete(ctx context.Context, id string) error
	// UpdateGenreName menyelaraskan salinan genre.name pada koleksi movies saat
	// nama genre diubah.
	UpdateGenreName(ctx context.Context, genreID, name string) error
	// ExistsByGenreID memeriksa apakah masih ada film aktif yang memakai genre.
	ExistsByGenreID(ctx context.Context, genreID string) (bool, error)
}

// movieDocument adalah bentuk film di koleksi movies.
type movieDocument struct {
	ID              bson.ObjectID        `bson:"_id"`
	Title           string               `bson:"title"`
	Description     string               `bson:"description"`
	PosterURL       string               `bson:"poster_url"`
	DurationMinutes int                  `bson:"duration_minutes"`
	Genre           genreSummaryDocument `bson:"genre"`
	CreatedAt       time.Time            `bson:"created_at"`
	UpdatedAt       time.Time            `bson:"updated_at"`
	DeletedAt       *time.Time           `bson:"deleted_at"`
}

// genreSummaryDocument adalah salinan genre di dalam film.
type genreSummaryDocument struct {
	ID   bson.ObjectID `bson:"_id"`
	Name string        `bson:"name"`
}

func (d movieDocument) toModel() model.Movie {
	return model.Movie{
		ID:              d.ID.Hex(),
		Title:           d.Title,
		Description:     d.Description,
		PosterURL:       d.PosterURL,
		DurationMinutes: d.DurationMinutes,
		Genre:           model.GenreSummary{ID: d.Genre.ID.Hex(), Name: d.Genre.Name},
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

func newGenreSummaryDocument(genre model.GenreSummary) (genreSummaryDocument, error) {
	genreID, err := parseID(genre.ID)
	if err != nil {
		return genreSummaryDocument{}, err
	}
	return genreSummaryDocument{ID: genreID, Name: genre.Name}, nil
}

type movieRepository struct {
	collection *mongo.Collection
}

func NewMovieRepository(db *mongo.Database) MovieRepository {
	return &movieRepository{collection: db.Collection("movies")}
}

func (r *movieRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "deleted_at", Value: 1}, {Key: "_id", Value: -1}},
			Options: options.Index().SetName("active_newest"),
		},
		{
			Keys:    bson.D{{Key: "genre._id", Value: 1}, {Key: "_id", Value: -1}},
			Options: options.Index().SetName("genre_newest"),
		},
	})
	if err != nil {
		return fmt.Errorf("membuat index movies: %w", err)
	}
	return nil
}

func (r *movieRepository) Create(ctx context.Context, movie model.Movie) (model.Movie, error) {
	genre, err := newGenreSummaryDocument(movie.Genre)
	if err != nil {
		return model.Movie{}, err
	}

	createdAt := now()
	document := movieDocument{
		ID:              bson.NewObjectID(),
		Title:           movie.Title,
		Description:     movie.Description,
		PosterURL:       movie.PosterURL,
		DurationMinutes: movie.DurationMinutes,
		Genre:           genre,
		CreatedAt:       createdAt,
		UpdatedAt:       createdAt,
	}
	if _, err := r.collection.InsertOne(ctx, document); err != nil {
		return model.Movie{}, translateError("menyimpan film", err)
	}
	return document.toModel(), nil
}

func (r *movieRepository) FindByID(ctx context.Context, id string) (model.Movie, error) {
	filter, err := activeMovie(id)
	if err != nil {
		return model.Movie{}, err
	}

	var document movieDocument
	if err := r.collection.FindOne(ctx, filter).Decode(&document); err != nil {
		return model.Movie{}, translateError("mencari film", err)
	}
	return document.toModel(), nil
}

func (r *movieRepository) FindAll(ctx context.Context, filter model.MovieFilter) ([]model.Movie, bool, error) {
	query := bson.D{{Key: "deleted_at", Value: nil}}
	if filter.Search != "" {
		query = append(query, bson.E{Key: "title", Value: bson.Regex{Pattern: searchPattern(filter.Search), Options: "i"}})
	}
	if filter.GenreID != "" {
		genreID, err := parseID(filter.GenreID)
		if err != nil {
			return nil, false, err
		}
		query = append(query, bson.E{Key: "genre._id", Value: genreID})
	}
	if filter.Before != "" {
		before, err := parseID(filter.Before)
		if err != nil {
			return nil, false, err
		}
		query = append(query, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}

	// Satu film tambahan diambil hanya untuk mengetahui apakah masih ada halaman
	// berikutnya, tanpa perlu menghitung seluruh koleksi.
	cursor, err := r.collection.Find(ctx, query, options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}).
		SetLimit(int64(filter.Limit)+1))
	if err != nil {
		return nil, false, translateError("mengambil daftar film", err)
	}
	var documents []movieDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, false, translateError("membaca daftar film", err)
	}

	hasMore := len(documents) > filter.Limit
	if hasMore {
		documents = documents[:filter.Limit]
	}
	movies := make([]model.Movie, 0, len(documents))
	for _, document := range documents {
		movies = append(movies, document.toModel())
	}
	return movies, hasMore, nil
}

func (r *movieRepository) Update(ctx context.Context, id string, changes model.MovieChanges) (model.Movie, error) {
	filter, err := activeMovie(id)
	if err != nil {
		return model.Movie{}, err
	}

	set := bson.D{{Key: "updated_at", Value: now()}}
	if changes.Title != nil {
		set = append(set, bson.E{Key: "title", Value: *changes.Title})
	}
	if changes.Description != nil {
		set = append(set, bson.E{Key: "description", Value: *changes.Description})
	}
	if changes.PosterURL != nil {
		set = append(set, bson.E{Key: "poster_url", Value: *changes.PosterURL})
	}
	if changes.DurationMinutes != nil {
		set = append(set, bson.E{Key: "duration_minutes", Value: *changes.DurationMinutes})
	}
	if changes.Genre != nil {
		genre, err := newGenreSummaryDocument(*changes.Genre)
		if err != nil {
			return model.Movie{}, err
		}
		set = append(set, bson.E{Key: "genre", Value: genre})
	}

	// Mengubah dan membaca hasilnya dalam satu operasi, supaya respons tidak
	// tercampur perubahan dari request lain.
	var document movieDocument
	err = r.collection.FindOneAndUpdate(ctx, filter, bson.D{{Key: "$set", Value: set}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&document)
	if err != nil {
		return model.Movie{}, translateError("mengubah film", err)
	}
	return document.toModel(), nil
}

func (r *movieRepository) SoftDelete(ctx context.Context, id string) error {
	filter, err := activeMovie(id)
	if err != nil {
		return err
	}

	result, err := r.collection.UpdateOne(ctx, filter,
		bson.D{{Key: "$set", Value: bson.D{{Key: "deleted_at", Value: now()}}}})
	if err != nil {
		return translateError("menghapus film", err)
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("menghapus film: %w", ErrNotFound)
	}
	return nil
}

// UpdateGenreName memperbarui salinan genre.name pada semua film dengan genre._id
// terkait bila namanya berbeda. Tanpa transaction, kegagalan di tengah dapat
// meninggalkan sebagian film dengan nama genre lama; mengulang operasi akan
// menyelaraskan sisanya secara idempoten.
func (r *movieRepository) UpdateGenreName(ctx context.Context, genreID, name string) error {
	objectID, err := parseID(genreID)
	if err != nil {
		return err
	}

	filter := bson.D{
		{Key: "genre._id", Value: objectID},
		{Key: "genre.name", Value: bson.D{{Key: "$ne", Value: name}}},
	}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "genre.name", Value: name}}}}
	if _, err := r.collection.UpdateMany(ctx, filter, update); err != nil {
		return translateError("menyelaraskan nama genre di film", err)
	}
	return nil
}

// ExistsByGenreID memeriksa apakah masih ada minimal satu film aktif
// (deleted_at == nil) yang memakai genre terkait.
func (r *movieRepository) ExistsByGenreID(ctx context.Context, genreID string) (bool, error) {
	objectID, err := parseID(genreID)
	if err != nil {
		return false, err
	}

	filter := bson.D{
		{Key: "genre._id", Value: objectID},
		{Key: "deleted_at", Value: nil},
	}
	count, err := r.collection.CountDocuments(ctx, filter, options.Count().SetLimit(1))
	if err != nil {
		return false, translateError("memeriksa pemakaian genre di film", err)
	}
	return count > 0, nil
}

// activeMovie membuat filter untuk satu film yang belum dihapus.
func activeMovie(id string) (bson.D, error) {
	movieID, err := parseID(id)
	if err != nil {
		return nil, err
	}
	return bson.D{{Key: "_id", Value: movieID}, {Key: "deleted_at", Value: nil}}, nil
}

// searchPattern membuat kata kunci dicari apa adanya, sehingga "(" atau ".*"
// tidak dibaca sebagai regex. Byte nol dan UTF-8 rusak ikut dirapikan karena
// MongoDB menolaknya, padahal itu hanya pencarian yang tidak menemukan apa pun.
func searchPattern(keyword string) string {
	pattern := regexp.QuoteMeta(strings.ToValidUTF8(keyword, "�"))
	return strings.ReplaceAll(pattern, "\x00", `\x00`)
}
