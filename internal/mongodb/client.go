package mongodb

import (
	"context"
	"fmt"
	"ollama-proxy/internal/domain"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoClient struct {
	client *mongo.Client
}

type jobDocument struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	UserID    bson.ObjectID `bson:"user_id"`
	Model     string        `bson:"model"`
	Prompt    string        `bson:"prompt"`
	Status    string        `bson:"status"`
	Response  string        `bson:"response,omitempty"`
	Error     string        `bson:"error,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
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

func (m *MongoClient) StoreJob(ctx context.Context, prompt string, model string, userID string) (domain.Job, error) {
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return domain.Job{}, fmt.Errorf("store job: invalid user ID: %w", err)
	}

	job := jobDocument{
		ID:        bson.NewObjectID(),
		UserID:    objectID,
		Prompt:    prompt,
		Model:     model,
		Status:    "queued",
		CreatedAt: time.Now().UTC(),
	}

	collection := m.client.Database("ollama_proxy").Collection("jobs")
	if _, err := collection.InsertOne(ctx, job); err != nil {
		return domain.Job{}, fmt.Errorf("store job: %w", err)
	}

	return job.toJob(), nil
}
