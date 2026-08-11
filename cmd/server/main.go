package main

import (
	log "github.com/sirupsen/logrus"

	"github.com/gin-gonic/gin"
	"github.com/muthu/cloud-native-book-platform/internal/cache"
	"github.com/muthu/cloud-native-book-platform/internal/config"
	"github.com/muthu/cloud-native-book-platform/internal/database"
	"github.com/muthu/cloud-native-book-platform/internal/handler"
	"github.com/muthu/cloud-native-book-platform/internal/metrics"
	"github.com/muthu/cloud-native-book-platform/internal/repository"
	"github.com/muthu/cloud-native-book-platform/internal/service"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	log.Info("Application starting")

	cfg := config.Load()
	db, err := database.Connect(cfg)

	if err != nil {
		log.Fatal(err)
	}
	log.Info("PostgreSQL connected successfully")

	redisClient, err := cache.Connect(cfg)

	if err != nil {
		log.Fatal(err)
	}
	log.Info("Redis connected successfully")
	_ = redisClient

	bookRepo := repository.NewBookRepository(db)
	bookService := service.NewBookRepository(bookRepo)
	bookHandler := handler.NewBookHandler(bookService)

	router := gin.Default()
	metrics.Register()
	router.Use(metrics.Middleware())

	router.POST("/books", bookHandler.CreateBook)
	router.GET("/books", bookHandler.GetAllBooks)
	router.GET("/books/:id", bookHandler.GetBookByID)
	router.PUT("/books/:id", bookHandler.UpdateBook)
	router.DELETE("/books/:id", bookHandler.DeleteBook)
	router.GET("/health", handler.Health)
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	log.Println("Server started on port 8080")

	router.Run(":8080")

}
