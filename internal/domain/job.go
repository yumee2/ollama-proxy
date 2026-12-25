package domain

import "time"

type Job struct {
	ID        string
	UserID    string
	Model     string
	Prompt    string
	Status    string
	Response  string
	Error     string
	CreatedAt time.Time
}
