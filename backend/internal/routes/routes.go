package routes

import (
	"backend/internal/handlers"
	"backend/internal/middlewares"
	"backend/internal/utils"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes() *gin.Engine {
	router := gin.Default()

	// Cors
	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		// AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health Check Route & Handler
	router.GET("/api/v1/health-check", func(c *gin.Context) {
		utils.JSON(c, http.StatusOK, true, "API is Running", nil)
	})

	// Auth
	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/signup", handlers.Signup)
		auth.POST("/login", handlers.Login)
		auth.POST("/refresh-session", handlers.RefreshSession)

		auth.Use(middlewares.Authenticate)
		{
			auth.POST("/logout", handlers.Logout)
		}
	}

	// Posts
	posts := router.Group("/api/v1/posts")
	{
		posts.GET("/get", handlers.GetAllPosts)
		posts.GET("/:id", handlers.GetPostById)

		posts.Use(middlewares.Authenticate)
		{
			posts.POST("/create", handlers.CreatePost)
			posts.PUT("/:id", handlers.UpdatePost)
			posts.DELETE("/:id", handlers.DeletePost)
			posts.POST("/:id/toggle-favorite", handlers.ToggleFavorite)
			posts.GET("/my-posts", handlers.GetMyPosts)
		}
	}

	return router
}
