package main

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gabex47/OpalChat/backend/internal/auth"
	"github.com/gabex47/OpalChat/backend/internal/messages"
	"github.com/gabex47/OpalChat/backend/internal/users"
	ws "github.com/gabex47/OpalChat/backend/internal/websocket"
)

func buildRouter(cfg Config, db *pgxpool.Pool, hub *ws.Hub) *gin.Engine {
	_ = os.MkdirAll(cfg.MediaDir, 0o755)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), corsMiddleware())

	authService := auth.NewService(db, cfg.JWTSecret)
	userRepo := users.NewRepository(db)
	messageRepo := messages.NewRepository(db)

	authHandler := auth.NewHandler(authService)
	userHandler := users.NewHandler(userRepo)
	messageHandler := messages.NewHandler(messageRepo, userRepo, messages.NewLocalMediaStore(cfg.MediaDir, "/uploads"))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"ok":      true,
			"service": "OpalChat API",
		})
	})

	router.Static("/uploads", cfg.MediaDir)
	router.GET("/ws", ws.Serve(hub, authService, messageRepo))

	api := router.Group("/api")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	protected := api.Group("")
	protected.Use(authService.Middleware())
	protected.POST("/auth/logout", authHandler.Logout)
	protected.GET("/me", userHandler.Me)
	protected.PUT("/me", userHandler.UpdateMe)
	protected.GET("/users/check", userHandler.CheckUsername)
	protected.GET("/users/search", userHandler.Search)
	protected.GET("/users/:username", userHandler.GetByUsername)
	protected.GET("/conversations", messageHandler.ListConversations)
	protected.POST("/conversations/dm", messageHandler.OpenDM)
	protected.GET("/conversations/:id/messages", messageHandler.ListMessages)
	protected.POST("/conversations/:id/messages", messageHandler.CreateMessage)
	protected.POST("/conversations/:id/read", messageHandler.MarkRead)
	protected.POST("/media", messageHandler.UploadMedia)

	return router
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			origin = "*"
		}

		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Allow-Methods", strings.Join([]string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		}, ", "))
		c.Header("Access-Control-Max-Age", "43200")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
