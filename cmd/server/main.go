package main

import (
	"url-shortener/internal/handler"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	urlRepository := repository.NewURLRepository()
	urlService := service.NewURLService(urlRepository)
	urlHandler := handler.NewURLHandler(urlService)

	r := gin.Default()

	// Register route here
	r.POST("/shorten", urlHandler.ShortenURL)

	r.Run(":8080")
}
