package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"agnos-backend/database"
	"agnos-backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {

	gin.SetMode(gin.TestMode)

	database.ConnectDB()

	r := gin.Default()

	routes.StaffRoutes(r)

	return r
}

func TestCreateStaff(t *testing.T) {

	router := setupRouter()

	body := []byte(`{
		"username":"unit_test_user",
		"password":"123456",
		"hospital":"Agnos Hospital"
	}`)

	req, _ := http.NewRequest(
		"POST",
		"/staff/create",
		bytes.NewBuffer(body),
	)

	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}