package main

import (
	"agnos-backend/database"
	"agnos-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	database.ConnectDB()

	router := gin.Default()

	routes.StaffRoutes(router)
	routes.ProfileRoutes(router)
	routes.PatientRoutes(router)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Agnos Backend Running",
		})
	})

	router.Run(":8080")
}