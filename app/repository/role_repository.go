package repository

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/aryaigede/TeaterKu/app/model"
)

// RoleRepository adalah akses data role.
type RoleRepository interface {
	// FindAll membaca semua role. Dipanggil sekali saat aplikasi menyala untuk
	// membangun helper.Authorizer, sehingga role baru berlaku setelah aplikasi
	// dijalankan ulang.
	FindAll(ctx context.Context) ([]model.Role, error)
	FindByID(ctx context.Context, id string) (model.Role, error)
	// EnsureExists dipakai seeder. Hasilnya true hanya bila role baru benar-benar
	// dibuat, jadi seed aman dijalankan berulang kali.
	EnsureExists(ctx context.Context, role model.Role) (bool, error)
}

// roleDocument adalah bentuk role di koleksi roles. _id berisi nama role,
// jadi tidak memakai ObjectID dan tidak perlu index tambahan.
type roleDocument struct {
	ID          string   `bson:"_id"`
	Description string   `bson:"description"`
	Permissions []string `bson:"permissions"`
}

func (d roleDocument) toModel() model.Role {
	return model.Role{ID: d.ID, Description: d.Description, Permissions: d.Permissions}
}

type roleRepository struct {
	collection *mongo.Collection
}

func NewRoleRepository(db *mongo.Database) RoleRepository {
	return &roleRepository{collection: db.Collection("roles")}
}

func (r *roleRepository) FindAll(ctx context.Context) ([]model.Role, error) {
	cursor, err := r.collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, translateError("mengambil daftar role", err)
	}
	var documents []roleDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, translateError("membaca daftar role", err)
	}
	roles := make([]model.Role, 0, len(documents))
	for _, document := range documents {
		roles = append(roles, document.toModel())
	}
	return roles, nil
}

func (r *roleRepository) FindByID(ctx context.Context, id string) (model.Role, error) {
	var document roleDocument
	if err := r.collection.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&document); err != nil {
		return model.Role{}, translateError("mencari role", err)
	}
	return document.toModel(), nil
}

// EnsureExists tidak menimpa role yang sudah ada: $setOnInsert hanya berlaku
// saat dokumennya baru dibuat.
func (r *roleRepository) EnsureExists(ctx context.Context, role model.Role) (bool, error) {
	// Slice nil akan tersimpan sebagai null, padahal maksudnya daftar kosong.
	permissions := role.Permissions
	if permissions == nil {
		permissions = []string{}
	}
	result, err := r.collection.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: role.ID}},
		bson.D{{Key: "$setOnInsert", Value: bson.D{
			{Key: "description", Value: role.Description},
			{Key: "permissions", Value: permissions},
		}}},
		options.UpdateOne().SetUpsert(true),
	)
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("menyimpan role %q: %w", role.ID, err)
	}
	return result.UpsertedCount == 1, nil
}
