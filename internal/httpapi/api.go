package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type GenerateResponse struct {
	Response string `json:"response"`
	Error    string `json:"error"`
}

type HttpHandler struct {
}

func NewHandler() *HttpHandler {
	return &HttpHandler{}
}

func (h *HttpHandler) GenerateResponse(c *gin.Context) {
	client := &http.Client{Timeout: 5 * time.Minute}
	body := `{"model":"qwen2.5-coder:1.5b","prompt":"What is Go programming language","stream":false}` // change the model in the config

	resp, err := client.Post("http://localhost:11434/api/generate",
		"application/json", strings.NewReader(body)) // change the address in the config
	if err != nil {
		log.Fatal("Could not reach Ollama: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not connect to  Ollama"})
		return
	}
	defer resp.Body.Close()

	var generateResponse GenerateResponse

	if err := json.NewDecoder(resp.Body).Decode(&generateResponse); err != nil {
		log.Fatal("Could not read Ollama's reply: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read Ollama's reply"})
		return
	}
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Ollama returned %s: %s", resp.Status, generateResponse.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": generateResponse.Error})
		return
	}

	c.JSON(http.StatusOK, gin.H{"response": generateResponse.Response})
}
