package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"link-storage-api/config"
)

func setupTestDB(t *testing.T) {
	// Use in-memory SQLite for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Create tables manually to avoid PostgreSQL-specific UUID function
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
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	return r
}

func TestRegister_Success(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()
	router.POST("/register", Register)

	payload := map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	}
	jsonPayload, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "User registered successfully", response["message"])
	assert.NotNil(t, response["user"])
}

func TestRegister_DuplicateEmail(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()
	router.POST("/register", Register)

	// Register first user
	payload := map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	}
	jsonPayload, _ := json.Marshal(payload)

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
	req1.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusCreated, w1.Code)

	// Try to register with same email
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
	req2.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusConflict, w2.Code)

	var response map[string]string
	err := json.Unmarshal(w2.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "User with this email already exists", response["error"])
}

func TestRegister_InvalidInput(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()
	router.POST("/register", Register)

	tests := []struct {
		name     string
		payload  map[string]string
		expected int
	}{
		{
			name: "Missing email",
			payload: map[string]string{
				"password": "password123",
			},
			expected: http.StatusBadRequest,
		},
		{
			name: "Missing password",
			payload: map[string]string{
				"email": "test@example.com",
			},
			expected: http.StatusBadRequest,
		},
		{
			name: "Invalid email format",
			payload: map[string]string{
				"email":    "invalid-email",
				"password": "password123",
			},
			expected: http.StatusBadRequest,
		},
		{
			name: "Password too short",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "12345",
			},
			expected: http.StatusBadRequest,
		},
		{
			name:     "Empty body",
			payload:  map[string]string{},
			expected: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonPayload, _ := json.Marshal(tt.payload)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expected, w.Code)
		})
	}
}

func TestLogin_Success(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()
	router.POST("/register", Register)
	router.POST("/login", Login)

	// Set JWT secret for testing
	os.Setenv("JWT_SECRET", "test_secret_key_for_testing_purposes_only")
	defer os.Unsetenv("JWT_SECRET")

	// Register user first
	registerPayload := map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	}
	jsonPayload, _ := json.Marshal(registerPayload)

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
	req1.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusCreated, w1.Code)

	// Login
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonPayload))
	req2.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w2.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.NotNil(t, response["token"])
	assert.NotNil(t, response["user"])
}

func TestLogin_InvalidCredentials(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()
	router.POST("/register", Register)
	router.POST("/login", Login)

	os.Setenv("JWT_SECRET", "test_secret_key_for_testing_purposes_only")
	defer os.Unsetenv("JWT_SECRET")

	// Register user
	registerPayload := map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	}
	jsonPayload, _ := json.Marshal(registerPayload)

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
	req1.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w1, req1)

	tests := []struct {
		name     string
		payload  map[string]string
		expected string
	}{
		{
			name: "Wrong password",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "wrongpassword",
			},
			expected: "Invalid email or password",
		},
		{
			name: "Non-existent user",
			payload: map[string]string{
				"email":    "nonexistent@example.com",
				"password": "password123",
			},
			expected: "Invalid email or password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonPayload, _ := json.Marshal(tt.payload)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusUnauthorized, w.Code)

			var response map[string]string
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, response["error"])
		})
	}
}

func TestLogin_InvalidInput(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter()
	router.POST("/login", Login)

	tests := []struct {
		name    string
		payload map[string]string
	}{
		{
			name: "Missing email",
			payload: map[string]string{
				"password": "password123",
			},
		},
		{
			name: "Missing password",
			payload: map[string]string{
				"email": "test@example.com",
			},
		},
		{
			name:    "Empty body",
			payload: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonPayload, _ := json.Marshal(tt.payload)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
