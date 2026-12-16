//go:build integration

// Package integration menguji kode dengan MongoDB sungguhan. Koleksi yang diuji
// dikosongkan, jadi nama database wajib berakhiran _test:
//
//	MONGO_DATABASE=teaterku_test go test -tags integration ./tests/integration
package integration

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/aryaigede/TeaterKu/database"
)

var testDB *mongo.Database

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	name := os.Getenv("MONGO_DATABASE")
	if !strings.HasSuffix(name, "_test") {
		fmt.Fprintln(os.Stderr, "MONGO_DATABASE harus berakhiran _test supaya data asli tidak terhapus")
		return 1
	}
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, uri, name, 50)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer db.Close(ctx)
	testDB = db.DB
	return m.Run()
}
