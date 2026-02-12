package controllers

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"link-storage-api/config"
	"link-storage-api/models"
)

type CreateLinkInput struct {
	URL   string `json:"url" binding:"required"`
	Title string `json:"title" binding:"required"`
}

type UpdateLinkInput struct {
	URL   string `json:"url" binding:"omitempty"`
	Title string `json:"title" binding:"omitempty"`
}

func isValidURL(str string) bool {
	u, err := url.Parse(str)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func CreateLink(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input CreateLinkInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate URL
	if !isValidURL(input.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format. URL must be a valid http or https URL"})
		return
	}

	link := models.Link{
		UserID: userID.(string),
		URL:    input.URL,
		Title:  input.Title,
	}

	if err := config.DB.Create(&link).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create link"})
		return
	}

	c.JSON(http.StatusCreated, link)
}

func GetLinks(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var links []models.Link
	if err := config.DB.Where("user_id = ?", userID.(string)).Find(&links).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch links"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"links": links})
}

func GetLink(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	linkID := c.Param("id")

	var link models.Link
	if err := config.DB.Where("id = ? AND user_id = ?", linkID, userID.(string)).First(&link).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
		return
	}

	c.JSON(http.StatusOK, link)
}

func UpdateLink(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	linkID := c.Param("id")

	var link models.Link
	if err := config.DB.Where("id = ? AND user_id = ?", linkID, userID.(string)).First(&link).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
		return
	}

	var input UpdateLinkInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate URL if provided
	if input.URL != "" {
		if !isValidURL(input.URL) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format. URL must be a valid http or https URL"})
			return
		}
		link.URL = input.URL
	}

	if input.Title != "" {
		link.Title = input.Title
	}

	if err := config.DB.Save(&link).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update link"})
		return
	}

	c.JSON(http.StatusOK, link)
}

func DeleteLink(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	linkID := c.Param("id")

	var link models.Link
	if err := config.DB.Where("id = ? AND user_id = ?", linkID, userID.(string)).First(&link).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
		return
	}

	if err := config.DB.Delete(&link).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete link"})
		return
	}

	c.Status(http.StatusNoContent)
}
