package mongodb

import (
	"fmt"
	"ollama-proxy/internal/domain"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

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

func jobToDocument(job domain.Job) (jobDocument, error) {
	id, err := bson.ObjectIDFromHex(job.ID)
	if err != nil {
		return jobDocument{}, fmt.Errorf("convert job ID: %w", err)
	}
	userID, err := bson.ObjectIDFromHex(job.UserID)
	if err != nil {
		return jobDocument{}, fmt.Errorf("convert user ID: %w", err)
	}

	return jobDocument{
		ID:        id,
		UserID:    userID,
		Model:     job.Model,
		Prompt:    job.Prompt,
		Status:    job.Status,
		Response:  job.Response,
		Error:     job.Error,
		CreatedAt: job.CreatedAt,
	}, nil
}

func (doc jobDocument) toJob() domain.Job {
	return domain.Job{
		ID:        doc.ID.Hex(),
		UserID:    doc.UserID.Hex(),
		Model:     doc.Model,
		Prompt:    doc.Prompt,
		Status:    doc.Status,
		Response:  doc.Response,
		Error:     doc.Error,
		CreatedAt: doc.CreatedAt,
	}
}
