package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"deeplumen-homework2-go/handlers"
)

func main() {
	r := gin.Default()

	r.POST("/deploy", handlers.Deploy)
	r.GET("/sites", handlers.ListSites)
	r.DELETE("/sites/:tenant", handlers.RemoveSite)
	r.GET("/dashboard", handlers.Dashboard)
	r.GET("/health", handlers.Health)

	log.Println("Starting server on :8000")
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
