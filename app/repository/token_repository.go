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

// TokenRepository adalah akses data refresh token.
type TokenRepository interface {
	// EnsureIndexes membuat index unik token_hash, index TTL expires_at, dan
	// index user_id.
	EnsureIndexes(ctx context.Context) error
	// Create menyimpan token baru. Yang diterima sudah berupa hash.
	Create(ctx context.Context, token model.RefreshToken) error
	// Revoke mencari token yang masih aktif (hash cocok, belum dicabut, dan
	// expires_at setelah now), mencabutnya, lalu mengembalikannya, semuanya
	// dalam satu FindOneAndUpdate. Dengan begitu satu token hanya bisa dipakai
	// sekali walaupun dikirim dua kali bersamaan. Token yang tidak ada, sudah
	// dicabut, atau kedaluwarsa mengembalikan ErrNotFound.
	//
	// now dikirim dari luar karena TTL index menghapus dokumen secara berkala,
	// bukan tepat waktu, jadi pemeriksaan kedaluwarsa tetap harus ada di query.
	Revoke(ctx context.Context, tokenHash string, now time.Time) (model.RefreshToken, error)
}

// tokenDocument adalah bentuk refresh token di koleksi refresh_tokens.
type tokenDocument struct {
	ID        bson.ObjectID `bson:"_id"`
	UserID    bson.ObjectID `bson:"user_id"`
	TokenHash string        `bson:"token_hash"`
	ExpiresAt time.Time     `bson:"expires_at"`
	RevokedAt *time.Time    `bson:"revoked_at"`
	CreatedAt time.Time     `bson:"created_at"`
}

func (d tokenDocument) toModel() model.RefreshToken {
	return model.RefreshToken{
		ID:        d.ID.Hex(),
		UserID:    d.UserID.Hex(),
		TokenHash: d.TokenHash,
		ExpiresAt: d.ExpiresAt,
		RevokedAt: d.RevokedAt,
		CreatedAt: d.CreatedAt,
	}
}

type tokenRepository struct {
	collection *mongo.Collection
}

func NewTokenRepository(db *mongo.Database) TokenRepository {
	return &tokenRepository{collection: db.Collection("refresh_tokens")}
}

func (r *tokenRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "token_hash", Value: 1}},
			Options: options.Index().SetName("token_hash_unique").SetUnique(true),
		},
		{
			// TTL 0 detik: dokumen dihapus setelah waktu di expires_at lewat.
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetName("expires_ttl").SetExpireAfterSeconds(0),
		},
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetName("by_user"),
		},
	})
	if err != nil {
		return fmt.Errorf("membuat index refresh_tokens: %w", err)
	}
	return nil
}

func (r *tokenRepository) Create(ctx context.Context, token model.RefreshToken) error {
	userID, err := parseID(token.UserID)
	if err != nil {
		return err
	}
	_, err = r.collection.InsertOne(ctx, tokenDocument{
		ID:        bson.NewObjectID(),
		UserID:    userID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt.UTC().Truncate(time.Millisecond),
		CreatedAt: now(),
	})
	if mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("menyimpan refresh token: %w", ErrDuplicate)
	}
	if err != nil {
		return translateError("menyimpan refresh token", err)
	}
	return nil
}

func (r *tokenRepository) Revoke(ctx context.Context, tokenHash string, at time.Time) (model.RefreshToken, error) {
	// Syarat "masih aktif" ada di filter, bukan diperiksa di Go setelah membaca.
	filter := bson.D{
		{Key: "token_hash", Value: tokenHash},
		{Key: "revoked_at", Value: nil},
		{Key: "expires_at", Value: bson.D{{Key: "$gt", Value: at}}},
	}
	var document tokenDocument
	err := r.collection.FindOneAndUpdate(ctx, filter,
		bson.D{{Key: "$set", Value: bson.D{{Key: "revoked_at", Value: at.UTC().Truncate(time.Millisecond)}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&document)
	if err != nil {
		return model.RefreshToken{}, translateError("mencabut refresh token", err)
	}
	return document.toModel(), nil
}
