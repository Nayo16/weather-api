package handlers

import (
	"net/http"
	"weather-api/database"
	"weather-api/models"

	"github.com/gin-gonic/gin"
)

// Subscribe a country
func SubscribeCountry(c *gin.Context) {
	var input struct {
		Country string `json:"country" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the logged-in user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Check if the user already has 5 subscriptions
	var count int64
	database.DB.Model(&models.Subscription{}).Where("user_id = ?", userID).Count(&count)
	if count >= 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You can subscribe to a maximum of 5 countries"})
		return
	}

	subscription := models.Subscription{
		UserID:  userID.(uint),
		Country: input.Country,
	}

	if err := database.DB.Create(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to subscribe"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Country subscribed successfully"})
}
