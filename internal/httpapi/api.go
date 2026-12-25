package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"ollama-proxy/internal/domain"
	"ollama-proxy/internal/jobs"
	"time"

	"github.com/gin-gonic/gin"
)

type GenerateResponse struct {
	Response string `json:"response"`
	Error    string `json:"error"`
}

type GenerateRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
}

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

func (h *HttpHandler) GenerateResponse(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error trying to parse json body")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client := &http.Client{Timeout: 5 * time.Minute}

	body, err := json.Marshal(struct {
		GenerateRequest
		Stream bool `json:"stream"`
	}{GenerateRequest: req, Stream: false})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not encode Ollama request"})
		return
	}
	resp, err := client.Post("http://localhost:11434/api/generate",
		"application/json", bytes.NewReader(body)) // change the address in the config
	if err != nil {
		log.Println("Could not reach Ollama: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not connect to  Ollama"})
		return
	}
	defer resp.Body.Close()

	var generateResponse GenerateResponse

	if err := json.NewDecoder(resp.Body).Decode(&generateResponse); err != nil {
		log.Println("Could not read Ollama's reply: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read Ollama's reply"})
		return
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("Ollama returned %s: %s", resp.Status, generateResponse.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": generateResponse.Error})
		return
	}

	c.JSON(http.StatusOK, gin.H{"response": generateResponse.Response})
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
