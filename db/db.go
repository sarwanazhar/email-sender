package db

import (
	"context"
	"fmt"
	"os"
	"time"

	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

var client *mongo.Client

// Connect establishes a global client once. Call this at app startup.
func Connect(ctx context.Context) (*mongo.Client, error) {
	log.Println("🔍 Starting MongoDB connection...")

	if client != nil {
		log.Println("✅ MongoDB client already connected")
		return client, nil
	}

	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Println("❌ MONGODB_URI environment variable not set")
		return nil, fmt.Errorf("you must set MONGODB_URI")
	}

	serverAPI := options.ServerAPI(options.ServerAPIVersion1) // Stable API
	opts := options.Client().
		ApplyURI(uri).
		SetServerAPIOptions(serverAPI).
		SetAppName("my-go-app")

	// short, bounded dial + ping contexts
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	log.Println("🔄 Attempting to connect to MongoDB...")
	c, err := mongo.Connect(dialCtx, opts)
	if err != nil {
		log.Printf("❌ Failed to connect to MongoDB: %v", err)
		return nil, err
	}

	log.Println("🔍 Testing MongoDB connection with ping...")
	if err := c.Ping(dialCtx, readpref.Primary()); err != nil {
		log.Printf("❌ Failed to ping MongoDB: %v", err)
		_ = c.Disconnect(context.Background())
		return nil, err
	}

	client = c
	log.Println("✅ Successfully connected to MongoDB!")

	// Log database info
	dbNames, err := client.ListDatabaseNames(ctx, bson.D{})
	if err != nil {
		log.Printf("⚠️ Could not list databases: %v", err)
	} else {
		log.Printf("📊 Available databases: %v", dbNames)
	}

	return client, nil
}

func Client() *mongo.Client { return client }

func Close(ctx context.Context) error {
	if client == nil {
		log.Println("ℹ️ MongoDB client is nil, nothing to close")
		return nil
	}

	log.Println("🔌 Closing MongoDB connection...")
	err := client.Disconnect(ctx)
	if err != nil {
		log.Printf("❌ Error closing MongoDB connection: %v", err)
	} else {
		log.Println("✅ MongoDB connection closed successfully")
	}
	client = nil
	return err
}

func Collection(dbName, coll string) *mongo.Collection {
	return client.Database(dbName).Collection(coll)
}
