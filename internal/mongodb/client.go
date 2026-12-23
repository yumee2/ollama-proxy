package mongodb

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoClient struct {
	client *mongo.Client
}

func NewMongoClient(ctx context.Context) (*MongoClient, error) {
	mclient, err := connect(ctx)
	if err != nil {
		return nil, err
	}

	return &MongoClient{client: mclient}, nil
}

func connect(ctx context.Context) (*mongo.Client, error) {
	const timeout = 5 * time.Second

	uri := strings.TrimSpace(os.Getenv("MONGODB_URI"))
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017" // TODO: remove it in prod
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("configure MongoDB client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := client.Ping(pingCtx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}

	return client, nil
}
