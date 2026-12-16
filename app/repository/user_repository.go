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

// UserRepository adalah akses data user.
type UserRepository interface {
	// EnsureIndexes membuat index unik username dan email dengan collation
	// tanpa pembeda huruf besar-kecil (RANCANGAN bagian 6.3).
	EnsureIndexes(ctx context.Context) error
	// Create mengisi id dan waktu. Username atau email yang sudah dipakai
	// mengembalikan ErrDuplicate.
	Create(ctx context.Context, user model.User) (model.User, error)
	FindByID(ctx context.Context, id string) (model.User, error)
	// FindByEmail harus memakai collation yang sama dengan index-nya, kalau
	// tidak "Andi@x.com" tidak ditemukan saat dicari dengan "ANDI@x.com".
	FindByEmail(ctx context.Context, email string) (model.User, error)
	// FindAll mengurutkan dari user terbaru. Nilai bool bernilai true bila
	// masih ada user setelah halaman ini.
	FindAll(ctx context.Context, filter model.UserFilter) ([]model.User, bool, error)
	// UpdateRole mengganti role satu user, lalu mengembalikan hasil akhirnya.
	UpdateRole(ctx context.Context, id, role string) (model.User, error)
}

// userDocument adalah bentuk user di koleksi users. Field password berisi hash
// bcrypt (RANCANGAN bagian 6.1).
type userDocument struct {
	ID        bson.ObjectID `bson:"_id"`
	Username  string        `bson:"username"`
	Email     string        `bson:"email"`
	Password  string        `bson:"password"`
	Role      string        `bson:"role"`
	IsActive  bool          `bson:"is_active"`
	CreatedAt time.Time     `bson:"created_at"`
}

func (d userDocument) toModel() model.User {
	return model.User{
		ID:           d.ID.Hex(),
		Username:     d.Username,
		Email:        d.Email,
		PasswordHash: d.Password,
		Role:         d.Role,
		IsActive:     d.IsActive,
		CreatedAt:    d.CreatedAt,
	}
}

type userRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) UserRepository {
	return &userRepository{collection: db.Collection("users")}
}

func (r *userRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetName("username_unique").SetUnique(true).SetCollation(ignoreCase()),
		},
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetName("email_unique").SetUnique(true).SetCollation(ignoreCase()),
		},
	})
	if err != nil {
		return fmt.Errorf("membuat index users: %w", err)
	}
	return nil
}

func (r *userRepository) Create(ctx context.Context, user model.User) (model.User, error) {
	document := userDocument{
		ID:        bson.NewObjectID(),
		Username:  user.Username,
		Email:     user.Email,
		Password:  user.PasswordHash,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: now(),
	}
	// Tidak dicek dulu lalu disimpan: index unik yang menolak nama ganda,
	// termasuk saat dua request datang bersamaan.
	_, err := r.collection.InsertOne(ctx, document)
	if mongo.IsDuplicateKeyError(err) {
		return model.User{}, fmt.Errorf("menyimpan user: %w", ErrDuplicate)
	}
	if err != nil {
		return model.User{}, translateError("menyimpan user", err)
	}
	return document.toModel(), nil
}

func (r *userRepository) FindByID(ctx context.Context, id string) (model.User, error) {
	userID, err := parseID(id)
	if err != nil {
		return model.User{}, err
	}

	var document userDocument
	if err := r.collection.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}).Decode(&document); err != nil {
		return model.User{}, translateError("mencari user", err)
	}
	return document.toModel(), nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (model.User, error) {
	var document userDocument
	err := r.collection.FindOne(ctx, bson.D{{Key: "email", Value: email}},
		options.FindOne().SetCollation(ignoreCase())).Decode(&document)
	if err != nil {
		return model.User{}, translateError("mencari user menurut email", err)
	}
	return document.toModel(), nil
}

func (r *userRepository) FindAll(ctx context.Context, filter model.UserFilter) ([]model.User, bool, error) {
	query := bson.D{}
	if filter.Before != "" {
		before, err := parseID(filter.Before)
		if err != nil {
			return nil, false, err
		}
		query = append(query, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}

	// Satu user tambahan hanya untuk mengetahui apakah ada halaman berikutnya.
	cursor, err := r.collection.Find(ctx, query, options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}).
		SetLimit(int64(filter.Limit)+1))
	if err != nil {
		return nil, false, translateError("mengambil daftar user", err)
	}
	var documents []userDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, false, translateError("membaca daftar user", err)
	}

	hasMore := len(documents) > filter.Limit
	if hasMore {
		documents = documents[:filter.Limit]
	}
	users := make([]model.User, 0, len(documents))
	for _, document := range documents {
		users = append(users, document.toModel())
	}
	return users, hasMore, nil
}

func (r *userRepository) UpdateRole(ctx context.Context, id, role string) (model.User, error) {
	userID, err := parseID(id)
	if err != nil {
		return model.User{}, err
	}

	var document userDocument
	err = r.collection.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: userID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "role", Value: role}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&document)
	if err != nil {
		return model.User{}, translateError("mengubah role user", err)
	}
	return document.toModel(), nil
}
