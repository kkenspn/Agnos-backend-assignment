package routes

import (
	"agnos-backend/handlers"

	"github.com/gin-gonic/gin"
)

func StaffRoutes(r *gin.Engine) {
	r.POST("/staff/create", handlers.CreateStaff)

	r.POST("/staff/login", handlers.LoginStaff)
}