package goodm

import (
	"context"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func testMongoURI() string {
	if uri := os.Getenv("MONGODB_URI"); uri != "" {
		return uri
	}
	return "mongodb://localhost:27017"
}

func TestConnectWithOptions_SetsGlobalDB(t *testing.T) {
	ctx := context.Background()
	opts := options.Client().ApplyURI(testMongoURI()).SetAppName("goodm-connect-test")
	db, err := ConnectWithOptions(ctx, opts, "goodm_connect_with_options")
	if err != nil {
		t.Skipf("MongoDB not available: %v", err)
	}
	t.Cleanup(func() {
		dbMu.Lock()
		globalDB = nil
		dbMu.Unlock()
		_ = db.Client().Disconnect(ctx)
	})
	if db.Name() != "goodm_connect_with_options" {
		t.Fatalf("db name = %q", db.Name())
	}
	if DB() != db {
		t.Fatal("ConnectWithOptions did not store the database globally")
	}
}
