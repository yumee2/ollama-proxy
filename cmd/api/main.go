package main

import (
	"context"
	"log"
	"ollama-proxy/internal/httpapi"
	"ollama-proxy/internal/jobs"
	"ollama-proxy/internal/mongodb"

	"github.com/gin-gonic/gin"
)

func main() {
	store, err := mongodb.NewMongoClient(context.TODO())
	if err != nil {
		panic(err)
	}
	jobService := jobs.NewService(store)
	handler := httpapi.NewHandler(jobService)
	router := gin.Default()
	router.POST("/job", handler.PostJob)
	log.Fatal(router.Run(":8080"))
}
