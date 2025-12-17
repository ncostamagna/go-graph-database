package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ncostamagna/go-graph-database/internal/config"
	"github.com/ncostamagna/go-graph-database/internal/database"
	"github.com/ncostamagna/go-graph-database/internal/handlers"
	"github.com/ncostamagna/go-graph-database/internal/repository"
	"github.com/ncostamagna/go-graph-database/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to Neo4j
	ctx := context.Background()
	db, err := database.NewNeo4jDB(cfg.Neo4jURI, cfg.Neo4jUsername, cfg.Neo4jPassword)
	if err != nil {
		log.Fatal("Failed to connect to Neo4j:", err)
	}
	defer db.Close(ctx)

	// Create constraints and indexes
	if err := db.CreateConstraints(ctx); err != nil {
		log.Fatal("Failed to create constraints:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.Driver)
	movieRepo := repository.NewMovieRepository(db.Driver)
	recommendationRepo := repository.NewRecommendationRepository(db.Driver)

	// Initialize services
	userService := service.NewUserService(userRepo)
	movieService := service.NewMovieService(movieRepo)
	recommendationService := service.NewRecommendationService(recommendationRepo)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	movieHandler := handlers.NewMovieHandler(movieService)
	recommendationHandler := handlers.NewRecommendationHandler(recommendationService)

	// Setup Gin router
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// User routes
		users := v1.Group("/users")
		{
			users.GET("/username/:username", userHandler.GetUserByUsername)
			users.GET("/:id/ratings", movieHandler.GetUserRatings)
			users.GET("/:id", userHandler.GetUser)
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.GetAllUsers)
		}

		// Movie routes
		movies := v1.Group("/movies")
		{
			movies.POST("", movieHandler.CreateMovie)
			movies.GET("", movieHandler.GetAllMovies)
			movies.GET("/:id", movieHandler.GetMovie)
			movies.GET("/genre/:genre", movieHandler.GetMoviesByGenre)
			movies.POST("/:id/rate/:userId", movieHandler.RateMovie)
			movies.GET("/:id/similar", recommendationHandler.GetSimilarMovies)
		}

		// Recommendation routes
		recommendations := v1.Group("/recommendations")
		{
			recommendations.GET("/collaborative/:userId", recommendationHandler.GetCollaborativeRecommendations)
			recommendations.GET("/content/:userId", recommendationHandler.GetContentBasedRecommendations)
			recommendations.GET("/trending", recommendationHandler.GetTrendingMovies)
		}
	}

	// Start server
	port := cfg.Port
	server := fmt.Sprintf(":%s", port)

	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📊 Neo4j Browser: http://localhost:7474")
	log.Printf("🎬 API: http://localhost:%s", port)
	log.Printf("📖 Health: http://localhost:%s/health", port)

	// Graceful shutdown
	go func() {
		if err := router.Run(server); err != nil {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.Close(ctx); err != nil {
		log.Fatal("Error closing database:", err)
	}

	log.Println("Server stopped")
}