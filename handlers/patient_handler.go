package handlers

import (
	"net/http"

	"agnos-backend/database"
	"agnos-backend/models"

	"github.com/gin-gonic/gin"
)

func SearchPatient(c *gin.Context) {

	hospital := c.GetString("hospital")

	query := database.DB.Where("hospital = ?", hospital)

	if nationalID := c.Query("national_id"); nationalID != "" {
		query = query.Where("national_id = ?", nationalID)
	}

	if passportID := c.Query("passport_id"); passportID != "" {
		query = query.Where("passport_id = ?", passportID)
	}

	if firstName := c.Query("first_name"); firstName != "" {
		query = query.Where("first_name_th ILIKE ? OR first_name_en ILIKE ?", "%"+firstName+"%", "%"+firstName+"%")
	}

	if lastName := c.Query("last_name"); lastName != "" {
		query = query.Where("last_name_th ILIKE ? OR last_name_en ILIKE ?", "%"+lastName+"%", "%"+lastName+"%")
	}

	if phone := c.Query("phone"); phone != "" {
		query = query.Where("phone = ?", phone)
	}

	if email := c.Query("email"); email != "" {
		query = query.Where("email = ?", email)
	}

	var patients []models.Patient

	if err := query.Find(&patients).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, patients)
}