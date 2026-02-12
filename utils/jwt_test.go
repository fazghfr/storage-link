package utils

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestGenerateToken(t *testing.T) {
	// Set test JWT secret
	os.Setenv("JWT_SECRET", "test_secret_key_for_testing_purposes_only")
	defer os.Unsetenv("JWT_SECRET")

	tests := []struct {
		name    string
		userID  string
		email   string
		wantErr bool
	}{
		{
			name:    "Valid token generation",
			userID:  "550e8400-e29b-41d4-a716-446655440000",
			email:   "test@example.com",
			wantErr: false,
		},
		{
			name:    "Token generation with empty userID",
			userID:  "",
			email:   "test@example.com",
			wantErr: false,
		},
		{
			name:    "Token generation with empty email",
			userID:  "550e8400-e29b-41d4-a716-446655440000",
			email:   "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GenerateToken(tt.userID, tt.email)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
			}
		})
	}
}

func TestGenerateToken_NoSecret(t *testing.T) {
	// Ensure no JWT_SECRET is set
	os.Unsetenv("JWT_SECRET")

	token, err := GenerateToken("user123", "test@example.com")
	assert.Error(t, err)
	assert.Empty(t, token)
	assert.Contains(t, err.Error(), "JWT_SECRET not set")
}

func TestValidateToken(t *testing.T) {
	// Set test JWT secret
	os.Setenv("JWT_SECRET", "test_secret_key_for_testing_purposes_only")
	defer os.Unsetenv("JWT_SECRET")

	// Generate a valid token first
	validToken, err := GenerateToken("550e8400-e29b-41d4-a716-446655440000", "test@example.com")
	assert.NoError(t, err)

	tests := []struct {
		name       string
		token      string
		wantErr    bool
		errMsg     string
		wantUserID string
		wantEmail  string
	}{
		{
			name:       "Valid token",
			token:      validToken,
			wantErr:    false,
			wantUserID: "550e8400-e29b-41d4-a716-446655440000",
			wantEmail:  "test@example.com",
		},
		{
			name:    "Invalid token format",
			token:   "invalid.token.here",
			wantErr: true,
			errMsg:  "token is malformed",
		},
		{
			name:    "Empty token",
			token:   "",
			wantErr: true,
			errMsg:  "token contains an invalid number of segments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := ValidateToken(tt.token)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, claims)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, claims)
				assert.Equal(t, tt.wantUserID, claims.UserID)
				assert.Equal(t, tt.wantEmail, claims.Email)
			}
		})
	}
}

func TestValidateToken_Expired(t *testing.T) {
	os.Setenv("JWT_SECRET", "test_secret_key_for_testing_purposes_only")
	defer os.Unsetenv("JWT_SECRET")

	// Create an expired token
	claims := JWTClaims{
		UserID: "user123",
		Email:  "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	assert.NoError(t, err)

	validatedClaims, err := ValidateToken(tokenString)
	assert.Error(t, err)
	assert.Nil(t, validatedClaims)
}

func TestValidateToken_WrongSecret(t *testing.T) {
	os.Setenv("JWT_SECRET", "correct_secret")

	// Generate token with correct secret
	token, err := GenerateToken("user123", "test@example.com")
	assert.NoError(t, err)

	// Change to wrong secret
	os.Setenv("JWT_SECRET", "wrong_secret")

	claims, err := ValidateToken(token)
	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestJWTClaimsStructure(t *testing.T) {
	claims := JWTClaims{
		UserID: "550e8400-e29b-41d4-a716-446655440000",
		Email:  "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", claims.UserID)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.NotNil(t, claims.ExpiresAt)
	assert.NotNil(t, claims.IssuedAt)
	assert.NotNil(t, claims.NotBefore)
}
