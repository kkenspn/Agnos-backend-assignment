package routes

import (
	"agnos-backend/handlers"
	"agnos-backend/middleware"

	"github.com/gin-gonic/gin"
)

func PatientRoutes(r *gin.Engine) {

	auth := r.Group("/")

	auth.Use(middleware.AuthMiddleware())

	auth.GET("/patient/search", handlers.SearchPatient)
}