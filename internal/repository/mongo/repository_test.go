package mongo

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestInsertedUpdateDocShape(t *testing.T) {
	now := time.Now().UTC()
	update := bson.M{
		"$set":         bson.M{"updated_at": now, "is_deleted": false},
		"$setOnInsert": bson.M{"message_id": "m1", "created_at": now},
	}
	if _, ok := update["$set"]; !ok {
		t.Fatal("missing $set")
	}
	if _, ok := update["$setOnInsert"]; !ok {
		t.Fatal("missing $setOnInsert")
	}
}

func TestMarkReadFilterRequiresUnreadStatus(t *testing.T) {
	filter := markReadFilter("u1", "m1")

	if got, ok := filter["user_id"]; !ok || got != "u1" {
		t.Fatalf("unexpected user_id filter: %v", got)
	}
	if got, ok := filter["message_id"]; !ok || got != "m1" {
		t.Fatalf("unexpected message_id filter: %v", got)
	}
	if got, ok := filter["is_deleted"]; !ok || got != false {
		t.Fatalf("unexpected is_deleted filter: %v", got)
	}
	if got, ok := filter["status"]; !ok || got != "unread" {
		t.Fatalf("expected unread status filter, got: %v", got)
	}
}
