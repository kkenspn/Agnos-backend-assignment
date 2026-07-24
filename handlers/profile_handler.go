package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Profile(c *gin.Context) {

	username, _ := c.Get("username")
	hospital, _ := c.Get("hospital")

	c.JSON(http.StatusOK, gin.H{
		"username": username,
		"hospital": hospital,
	})
}