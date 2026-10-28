// Package main is the entry point for the SeanPe API Server
//
//	@title			SeanPe API Server
//	@version		1.0.0
//	@description	A general-purpose API server for Sean's k3s cluster homelab
//
//	@host		api.seanpe.io
//	@BasePath	/api/v1
//	@schemes	https
//
//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						X-API-Key
//	@description				Required for POST, PUT and DELETE. Reads are public.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"seanpe-api/internal/api"
	"seanpe-api/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // PostgreSQL driver - the underscore means "import for side effects only"

	// Swagger imports
	_ "seanpe-api/docs" // Generated swagger docs (blank import)

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// Load .env file (like dotenv in Node.js)
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Connect to PostgreSQL
	// This is like: const pool = new Pool({ connectionString: process.env.DATABASE_URL })
	database, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close() // Like pool.end() - cleanup when main() exits

	// Verify the connection works
	if err := database.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	log.Println("Connected to database!")

	// Create sqlc queries instance - this wraps the db connection
	queries := db.New(database)

	// Create Gin router (like express())
	router := gin.Default()

	// CORS for the poker-trainer PWA. router.Use runs even for unmatched routes, which is
	// how the browser's OPTIONS preflight gets answered.
	router.Use(api.CORS(os.Getenv("CORS_ALLOWED_ORIGINS"), os.Getenv("ENVIRONMENT") == "production"))

	// Swagger UI route - access at /swagger/index.html
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes. Reads are public; POST/PUT/DELETE need the X-API-Key header.
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Println("Warning: API_KEY not set - write routes will return 503")
	}
	v1 := router.Group("/api/v1", api.RequireAPIKeyForWrites(apiKey))
	{
		// PKMS routes (existing)
		pkmsGroup := v1.Group("/pkms")
		api.PKMSRouter(pkmsGroup)

		// Quotes routes (new!)
		quotesGroup := v1.Group("/quotes")
		api.QuotesRouter(quotesGroup, queries)

		blogGroup := v1.Group("/blog")
		api.BlogRouter(blogGroup)

		spoonsGroup := v1.Group("/spoons")
		api.SpoonRouter(spoonsGroup, queries)

		pokerGroup := v1.Group("/poker")
		api.PokerRouter(pokerGroup, queries)
	}

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "SeanPe API Server",
			"version": "1.0.0",
		})
	})

	// Health check (for Kubernetes probes)
	router.GET("/health", func(c *gin.Context) {
		// Also verify DB is still connected
		if err := database.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s...\n", port)
	log.Printf("Swagger UI available at http://localhost:%s/swagger/index.html\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
