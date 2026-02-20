package handlers

import (
	"net/http"
	"weather-api/database"
	"weather-api/models"

	"github.com/gin-gonic/gin"
)

func CreateWeather(c *gin.Context) {
	var input models.Weather

	// Bind JSON request body into struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Save to database
	if err := database.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save weather",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Weather created successfully",
		"data":    input,
	})
}
