package worker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type generateResponse struct {
	Response string `json:"response"`
	Error    string `json:"error"`
}

func generate(model string, prompt string) (response string, err error) {
	client := &http.Client{Timeout: 5 * time.Minute}

	body, err := json.Marshal(struct {
		Prompt string `json:"prompt"`
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}{Prompt: prompt, Model: model, Stream: false})
	if err != nil {
		log.Println("Could not encode olllama request: ", err)
		return "", fmt.Errorf("error trying to generate resonse: %w", err)
	}
	resp, err := client.Post("http://localhost:11434/api/generate",
		"application/json", bytes.NewReader(body)) // TODO: change the address in the config
	if err != nil {
		log.Println("Could not reach Ollama: ", err)
		return "", fmt.Errorf("could not connect to Ollama")
	}
	defer resp.Body.Close()

	var generateResponse generateResponse

	if err = json.NewDecoder(resp.Body).Decode(&generateResponse); err != nil {
		log.Println("Could not read Ollama's reply: ", err)
		return "", fmt.Errorf("could not read Ollama reply")
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("Ollama returned %s: %s", resp.Status, generateResponse.Error)
		return "", fmt.Errorf("error: %s", generateResponse.Error)
	}

	return generateResponse.Response, nil
}
