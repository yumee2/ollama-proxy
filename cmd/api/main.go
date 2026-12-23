package main

import (
	"log"
	"ollama-proxy/internal/httpapi"

	"github.com/gin-gonic/gin"
)

func main() {
	handler := httpapi.NewHandler()
	router := gin.Default()
	router.POST("/generate", handler.GenerateResponse)
	log.Fatal(router.Run(":8080"))
}
