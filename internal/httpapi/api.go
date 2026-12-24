package httpapi

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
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

type HttpHandler struct {
}

func NewHandler() *HttpHandler {
	return &HttpHandler{}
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
