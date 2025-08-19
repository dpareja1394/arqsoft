package routes

import (
	"time"
	"user-client-read-api-go/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	handler := handlers.NewUserAccountHandler()

	router.GET("/api/user-account", handler.GetUserClientAccounts)
	router.GET("/api/user-account/:user-id", handler.GetUserAccountById)
	router.GET("/api/user-account/email/:email", handler.GetUserAccountByEmail)
}
