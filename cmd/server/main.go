package main

import (
	"fmt"
	"log"
	"swiflet-backend/internal/config"
	"swiflet-backend/internal/database"
	"swiflet-backend/internal/handlers"
	"swiflet-backend/internal/middleware"
	"swiflet-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	if len(cfg.JWT.Secret) < 32 || cfg.Database.Password == "" || cfg.TimescaleDB.Password == "" {
		log.Fatal("set DB_PASSWORD, TIMESCALE_PASSWORD and JWT_SECRET (32+ characters)")
	}
	gin.SetMode(cfg.Server.Mode)

	// Initialize database connections
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize MQTT service
	mqttService, err := services.NewMQTTService(cfg, db)
	if err != nil {
		log.Printf("Warning: Failed to initialize MQTT service: %v", err)
		log.Println("Server will continue without MQTT functionality")
		mqttService = nil
	} else {
		// Connect to MQTT broker with retry
		if err := mqttService.ConnectWithRetry(5); err != nil {
			log.Printf("Warning: Failed to connect to MQTT broker after retries: %v", err)
			log.Println("Server will continue without MQTT functionality")
			mqttService = nil
		} else {
			defer mqttService.Disconnect()
		}
	}

	// Initialize S3 service
	var s3Service *services.S3Service
	if cfg.S3.AccessKey != "" || cfg.S3.SecretKey != "" {
		s3Service, err = services.NewS3Service(cfg)
		if err != nil {
			log.Fatal("Failed to create S3 service:", err)
		}
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, cfg)
	userHandler := handlers.NewUserHandler(db)
	articleHandler := handlers.NewArticleHandler(db)
	iotHandler := handlers.NewIoTHandler(db)
	tagHandler := handlers.NewTagHandler(db)
	commentHandler := handlers.NewCommentHandler(db)
	ebookHandler := handlers.NewEBookHandler(db, s3Service)
	uploadHandler := handlers.NewUploadHandler(db, s3Service)

	// Setup router
	router := setupRouter(cfg, authHandler, userHandler, articleHandler, iotHandler, tagHandler, commentHandler, ebookHandler, uploadHandler)

	// Start server
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s", serverAddr)

	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(cfg *config.Config, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler,
	articleHandler *handlers.ArticleHandler, iotHandler *handlers.IoTHandler, tagHandler *handlers.TagHandler,
	commentHandler *handlers.CommentHandler, ebookHandler *handlers.EBookHandler, uploadHandler *handlers.UploadHandler) *gin.Engine {
	router := gin.New()

	// Add middleware
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(gin.Recovery())

	// Health check endpoint - handles both GET and HEAD requests
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"version": "0.0.3",
		})
	})

	router.HEAD("/health", func(c *gin.Context) {
		c.Status(200)
	})

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Smartlet Backend API",
			"version": "0.0.3",
			"status":  "running",
		})
	})

	// robots.txt endpoint
	router.GET("/robots.txt", func(c *gin.Context) {
		c.String(200, "User-agent: *\nDisallow: /")
	})

	// API v1 routes
	v1 := router.Group("/v1")
	{
		// Auth routes (no auth required)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Users routes
			users := protected.Group("/users")
			{
				users.GET("", userHandler.ListUsers)
				users.POST("", notImplemented)
				users.GET("/:id", userHandler.GetUser)
				users.PATCH("/:id", userHandler.UpdateUser)
				users.DELETE("/:id", userHandler.DeleteUser)
			}

			// Articles routes
			articles := protected.Group("/articles")
			{
				articles.GET("", articleHandler.ListArticles)
				articles.POST("", articleHandler.CreateArticle)
				articles.GET("/:id", articleHandler.GetArticle)
				articles.PATCH("/:id", articleHandler.UpdateArticle)
				articles.DELETE("/:id", articleHandler.DeleteArticle)
			}

			// Tags routes
			tags := protected.Group("/tags")
			{
				tags.GET("", tagHandler.ListTags)
				tags.POST("", tagHandler.CreateTag)
				tags.GET("/:id", tagHandler.GetTag)
				tags.PATCH("/:id", tagHandler.UpdateTag)
				tags.DELETE("/:id", tagHandler.DeleteTag)
				tags.GET("/:id/articles", tagHandler.GetTagArticles)
			}

			// Comments routes - moved to avoid conflicts
			comments := protected.Group("/comments")
			{
				comments.GET("/article/:article_id", commentHandler.ListComments)
				comments.POST("/article/:article_id", commentHandler.CreateComment)
				comments.GET("/article/:article_id/:comment_id", commentHandler.GetComment)
				comments.PATCH("/article/:article_id/:comment_id", commentHandler.UpdateComment)
				comments.DELETE("/article/:article_id/:comment_id", commentHandler.DeleteComment)
				comments.GET("/user/:user_id", commentHandler.GetUserComments)
			}

			// EBooks routes
			ebooks := protected.Group("/ebooks")
			{
				ebooks.GET("", ebookHandler.ListEBooks)
				ebooks.POST("", ebookHandler.CreateEBook)
				ebooks.GET("/:id", ebookHandler.GetEBook)
				ebooks.PATCH("/:id", ebookHandler.UpdateEBook)
				ebooks.DELETE("/:id", ebookHandler.DeleteEBook)
				ebooks.GET("/:id/download", ebookHandler.DownloadEBook)
			}

			// Upload routes
			uploads := protected.Group("/upload")
			{
				uploads.POST("/profile", uploadHandler.UploadUserProfile)
				uploads.POST("/article", uploadHandler.UploadArticleCover)
				uploads.POST("/ebook", uploadHandler.UploadEBookFile)
			}

			// Videos routes (placeholder)
			videos := protected.Group("/videos")
			{
				videos.GET("", notImplemented)
				videos.POST("", notImplemented)
			}

			// Market routes (placeholder)
			protected.Group("/weekly-prices").
				GET("", notImplemented).
				POST("", notImplemented)

			protected.Group("/harvests").
				GET("", notImplemented).
				POST("", notImplemented)

			protected.Group("/harvest-sales").
				GET("", notImplemented).
				POST("", notImplemented)

			// IoT routes
			houses := protected.Group("/swiflet-houses")
			{
				houses.GET("", iotHandler.ListSwifletHouses)
				houses.POST("", iotHandler.CreateSwifletHouse)
			}

			devices := protected.Group("/iot-devices")
			{
				devices.GET("", iotHandler.ListIoTDevices)
				devices.POST("", iotHandler.CreateIoTDevice)
			}

			sensors := protected.Group("/sensors")
			{
				sensors.GET("", iotHandler.ListSensors)
			}

			// Request routes (placeholder)
			protected.Group("/installation-requests").
				GET("", notImplemented).
				POST("", notImplemented)

			protected.Group("/maintenance-requests").
				GET("", notImplemented).
				POST("", notImplemented)

			protected.Group("/uninstallation-requests").
				GET("", notImplemented).
				POST("", notImplemented)

			// Transaction routes (placeholder)
			protected.Group("/transactions").
				GET("", notImplemented).
				POST("", notImplemented)

			protected.Group("/memberships").
				GET("", notImplemented).
				POST("", notImplemented)
		}
	}

	return router
}
func notImplemented(c *gin.Context) { c.JSON(501, gin.H{"error": "Feature not implemented"}) }
