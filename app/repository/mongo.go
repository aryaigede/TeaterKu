package repository

import (
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// parseID mengubah id dari client menjadi ObjectID.
func parseID(id string) (bson.ObjectID, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return bson.NilObjectID, fmt.Errorf("%w: %q", ErrInvalidID, id)
	}
	return objectID, nil
}

// translateError mengganti error driver dengan error milik repository dan
// menambahkan keterangan operasi untuk log.
func translateError(operation string, err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return fmt.Errorf("%s: %w", operation, ErrNotFound)
	}
	return fmt.Errorf("%s: %w", operation, err)
}

// ignoreCase membuat "Aksi" dan "aksi" dianggap sama. Query yang mencari nama
// harus memakai collation yang sama dengan index-nya.
func ignoreCase() *options.Collation {
	return &options.Collation{Locale: "en", Strength: 2}
}

// now mengikuti ketelitian MongoDB, yaitu UTC sampai milidetik.
func now() time.Time {
	return time.Now().UTC().Truncate(time.Millisecond)
}
