package handlers

import (
	"net/http"

	"agnos-backend/database"
	"agnos-backend/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"agnos-backend/utils"
)

type CreateStaffRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Hospital string `json:"hospital" binding:"required"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Hospital string `json:"hospital" binding:"required"`
}

func CreateStaff(c *gin.Context) {

	var req CreateStaffRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Cannot hash password",
		})
		return
	}

	staff := models.Staff{
		Username: req.Username,
		Password: string(hashedPassword),
		Hospital: req.Hospital,
	}

	result := database.DB.Create(&staff)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Staff created successfully",
	})
}

func LoginStaff(c *gin.Context) {

	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	var staff models.Staff

	result := database.DB.Where(
		"username = ? AND hospital = ?",
		req.Username,
		req.Hospital,
	).First(&staff)

	if result.Error != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid username or hospital",
		})

		return
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(staff.Password),
		[]byte(req.Password),
	)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Wrong password",
		})

		return
	}

	token, err := utils.GenerateToken(
		staff.Username,
		staff.Hospital,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Cannot generate token",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}