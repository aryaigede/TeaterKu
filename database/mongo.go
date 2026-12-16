// Package database mengurus koneksi ke MongoDB.
package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	connectTimeout   = 5 * time.Second
	operationTimeout = 10 * time.Second
)

// Mongo membungkus client supaya package lain tidak perlu mengenal driver untuk
// sekadar memeriksa atau menutup koneksi.
type Mongo struct {
	client *mongo.Client
	DB     *mongo.Database
}

// Connect membuka koneksi dan memastikan server benar-benar menjawab.
// mongo.Connect sendiri tidak menghubungi server, jadi tanpa Ping aplikasi
// tetap menyala walaupun database-nya mati.
func Connect(ctx context.Context, uri, databaseName string, maxPoolSize uint64) (*Mongo, error) {
	opts := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(maxPoolSize).
		SetServerSelectionTimeout(connectTimeout).
		SetTimeout(operationTimeout)
	if err := opts.Validate(); err != nil {
		// Error aslinya tidak diteruskan karena bisa memuat potongan URI.
		return nil, errors.New("MONGO_URI tidak valid, contoh: mongodb://localhost:27017")
	}

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("membuat client MongoDB: %w", err)
	}

	db := &Mongo{client: client, DB: client.Database(databaseName)}
	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := db.Ping(pingCtx); err != nil {
		_ = client.Disconnect(context.WithoutCancel(ctx))
		return nil, fmt.Errorf("MongoDB tidak bisa dihubungi: %w", err)
	}
	return db, nil
}

// Ping memeriksa apakah MongoDB masih menjawab.
func (m *Mongo) Ping(ctx context.Context) error {
	return m.client.Ping(ctx, nil)
}

// Close menunggu operasi yang masih berjalan lalu menutup semua koneksi.
func (m *Mongo) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}
