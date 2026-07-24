package routes

import (
	"agnos-backend/handlers"
	"agnos-backend/middleware"

	"github.com/gin-gonic/gin"
)

func ProfileRoutes(r *gin.Engine) {

	auth := r.Group("/")

	auth.Use(middleware.AuthMiddleware())

	auth.GET("/profile", handlers.Profile)
}