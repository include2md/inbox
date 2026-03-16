package mongo

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestInsertedUpdateDocShape(t *testing.T) {
	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{"updated_at": now, "is_deleted": false},
		"$setOnInsert": bson.M{"message_id": "m1", "created_at": now},
	}
	if _, ok := update["$set"]; !ok {
		t.Fatal("missing $set")
	}
	if _, ok := update["$setOnInsert"]; !ok {
		t.Fatal("missing $setOnInsert")
	}
}
