package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"ollama-proxy/internal/domain"
	"ollama-proxy/internal/jobs"

	"github.com/gin-gonic/gin"
)

type PostJob struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
	UserID string `json:"user_id"`
}

type JobServiceInterface interface {
	CreateJob(ctx context.Context, model, prompt, userID string) (domain.Job, error)
}

type HttpHandler struct {
	jobService JobServiceInterface
}

func NewHandler(js JobServiceInterface) *HttpHandler {
	return &HttpHandler{jobService: js}
}

func (h *HttpHandler) PostJob(c *gin.Context) {
	var req PostJob
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error trying to parse json body")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.jobService.CreateJob(c, req.Model, req.Prompt, req.UserID)
	if err != nil {
		if errors.Is(err, jobs.ModelIsRequired) || errors.Is(err, jobs.PromptIsRequired) || errors.Is(err, jobs.UserIDIsRequired) {
			c.JSON(400, gin.H{"error": err.Error()})
			log.Default().Println("error: %w", err)
			return
		} else {
			log.Default().Println("error: %w", err)
			c.JSON(500, gin.H{"error": "server side error"})
			return
		}
	}

	c.JSON(201, job)
}
