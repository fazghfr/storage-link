package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"link-storage-api/config"
	"link-storage-api/models"
	"link-storage-api/utils"
)

func setupLinkTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Create tables manually
	err = db.Exec(`
		CREATE TABLE users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		)
	`).Error
	if err != nil {
		t.Fatalf("Failed to create users table: %v", err)
	}

	err = db.Exec(`
		CREATE TABLE links (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			url TEXT NOT NULL,
			title TEXT NOT NULL,
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		)
	`).Error
	if err != nil {
		t.Fatalf("Failed to create links table: %v", err)
	}

	config.DB = db
	return db
}

func createTestUser(t *testing.T, db *gorm.DB, email, password string) *models.User {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	user := &models.User{
		ID:           "user-" + email,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err = db.Create(user).Error
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	return user
}

func createTestLink(t *testing.T, db *gorm.DB, userID, url, title string) *models.Link {
	link := &models.Link{
		ID:        "link-" + title,
		UserID:    userID,
		URL:       url,
		Title:     title,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := db.Create(link).Error
	if err != nil {
		t.Fatalf("Failed to create test link: %v", err)
	}

	return link
}

func getTestToken(t *testing.T, userID, email string) string {
	os.Setenv("JWT_SECRET", "test_secret_key_for_testing_purposes_only")
	token, err := utils.GenerateToken(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate test token: %v", err)
	}
	return token
}

func TestCreateLink_Success(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.POST("/links", func(c *gin.Context) {
		c.Set("userID", user.ID)
		CreateLink(c)
	})

	payload := map[string]string{
		"url":   "https://example.com",
		"title": "Example Website",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/links", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response models.Link
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", response.URL)
	assert.Equal(t, "Example Website", response.Title)
	assert.Equal(t, user.ID, response.UserID)
}

func TestCreateLink_InvalidURL(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.POST("/links", func(c *gin.Context) {
		c.Set("userID", user.ID)
		CreateLink(c)
	})

	tests := []struct {
		name  string
		url   string
		title string
	}{
		{
			name:  "Missing protocol",
			url:   "example.com",
			title: "Example",
		},
		{
			name:  "FTP protocol",
			url:   "ftp://example.com",
			title: "Example",
		},
		{
			name:  "Empty URL",
			url:   "",
			title: "Example",
		},
		{
			name:  "Whitespace URL",
			url:   "   ",
			title: "Example",
		},
		{
			name:  "Invalid format",
			url:   "not-a-url",
			title: "Example",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := map[string]string{
				"url":   tt.url,
				"title": tt.title,
			}
			jsonPayload, _ := json.Marshal(payload)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/links", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)

			var response map[string]string
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			// Should get either "required" or "Invalid URL" error
			errMsg := response["error"]
			assert.True(t,
				bytes.Contains([]byte(errMsg), []byte("Invalid URL")) ||
					bytes.Contains([]byte(errMsg), []byte("required")),
				"Expected error to contain 'Invalid URL' or 'required', got: %s", errMsg)
		})
	}
}

func TestCreateLink_MissingAuth(t *testing.T) {
	router := setupTestRouter()
	router.POST("/links", CreateLink)

	payload := map[string]string{
		"url":   "https://example.com",
		"title": "Example Website",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/links", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateLink_MissingFields(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.POST("/links", func(c *gin.Context) {
		c.Set("userID", user.ID)
		CreateLink(c)
	})

	tests := []struct {
		name    string
		payload map[string]string
	}{
		{
			name:    "Missing URL",
			payload: map[string]string{"title": "Example"},
		},
		{
			name:    "Missing title",
			payload: map[string]string{"url": "https://example.com"},
		},
		{
			name:    "Empty payload",
			payload: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonPayload, _ := json.Marshal(tt.payload)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/links", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestGetLinks_Success(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	// Create some links
	createTestLink(t, db, user.ID, "https://google.com", "Google")
	createTestLink(t, db, user.ID, "https://github.com", "GitHub")

	// Create another user with links
	otherUser := createTestUser(t, db, "other@example.com", "password123")
	createTestLink(t, db, otherUser.ID, "https://other.com", "Other")

	router := setupTestRouter()
	router.GET("/links", func(c *gin.Context) {
		c.Set("userID", user.ID)
		GetLinks(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/links", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string][]models.Link
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response["links"], 2)
}

func TestGetLinks_Empty(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.GET("/links", func(c *gin.Context) {
		c.Set("userID", user.ID)
		GetLinks(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/links", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string][]models.Link
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response["links"], 0)
}

func TestGetLink_Success(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)
	link := createTestLink(t, db, user.ID, "https://example.com", "Example")

	router := setupTestRouter()
	router.GET("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		GetLink(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/links/"+link.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Link
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, link.ID, response.ID)
	assert.Equal(t, link.URL, response.URL)
	assert.Equal(t, link.Title, response.Title)
}

func TestGetLink_NotFound(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.GET("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		GetLink(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/links/non-existent-id", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Link not found", response["error"])
}

func TestGetLink_OtherUserLink(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	otherUser := createTestUser(t, db, "other@example.com", "password123")
	otherLink := createTestLink(t, db, otherUser.ID, "https://other.com", "Other")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.GET("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		GetLink(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/links/"+otherLink.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateLink_Success(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)
	link := createTestLink(t, db, user.ID, "https://old.com", "Old Title")

	router := setupTestRouter()
	router.PUT("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		UpdateLink(c)
	})

	payload := map[string]string{
		"url":   "https://new.com",
		"title": "New Title",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/links/"+link.ID, bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Link
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "https://new.com", response.URL)
	assert.Equal(t, "New Title", response.Title)
}

func TestUpdateLink_Partial(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)
	link := createTestLink(t, db, user.ID, "https://example.com", "Old Title")

	router := setupTestRouter()
	router.PUT("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		UpdateLink(c)
	})

	// Only update title
	payload := map[string]string{
		"title": "New Title Only",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/links/"+link.ID, bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Link
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", response.URL) // Should remain unchanged
	assert.Equal(t, "New Title Only", response.Title)
}

func TestUpdateLink_InvalidURL(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)
	link := createTestLink(t, db, user.ID, "https://example.com", "Title")

	router := setupTestRouter()
	router.PUT("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		UpdateLink(c)
	})

	payload := map[string]string{
		"url": "invalid-url",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/links/"+link.ID, bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateLink_NotFound(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.PUT("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		UpdateLink(c)
	})

	payload := map[string]string{
		"title": "New Title",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/links/non-existent", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteLink_Success(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)
	link := createTestLink(t, db, user.ID, "https://example.com", "Title")

	router := setupTestRouter()
	router.DELETE("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		DeleteLink(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/links/"+link.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, w.Body.String())

	// Verify link is deleted
	var count int64
	db.Model(&models.Link{}).Where("id = ?", link.ID).Count(&count)
	assert.Equal(t, int64(0), count)
}

func TestDeleteLink_NotFound(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.DELETE("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		DeleteLink(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/links/non-existent", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteLink_OtherUserLink(t *testing.T) {
	db := setupLinkTestDB(t)
	user := createTestUser(t, db, "test@example.com", "password123")
	otherUser := createTestUser(t, db, "other@example.com", "password123")
	otherLink := createTestLink(t, db, otherUser.ID, "https://other.com", "Other")
	token := getTestToken(t, user.ID, user.Email)

	router := setupTestRouter()
	router.DELETE("/links/:id", func(c *gin.Context) {
		c.Set("userID", user.ID)
		DeleteLink(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/links/"+otherLink.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{
			name:     "Valid HTTPS URL",
			url:      "https://example.com",
			expected: true,
		},
		{
			name:     "Valid HTTP URL",
			url:      "http://example.com",
			expected: true,
		},
		{
			name:     "Valid URL with path",
			url:      "https://example.com/path/to/resource",
			expected: true,
		},
		{
			name:     "Valid URL with query",
			url:      "https://example.com?query=value",
			expected: true,
		},
		{
			name:     "Missing protocol",
			url:      "example.com",
			expected: false,
		},
		{
			name:     "FTP protocol",
			url:      "ftp://example.com",
			expected: false,
		},
		{
			name:     "File protocol",
			url:      "file:///etc/passwd",
			expected: false,
		},
		{
			name:     "JavaScript protocol",
			url:      "javascript:alert('xss')",
			expected: false,
		},
		{
			name:     "Empty string",
			url:      "",
			expected: false,
		},
		{
			name:     "Just text",
			url:      "not a url",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidURL(tt.url)
			assert.Equal(t, tt.expected, result)
		})
	}
}
