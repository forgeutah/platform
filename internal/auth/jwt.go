package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTService handles JWT token generation and validation
type JWTService struct {
	config      *Config
	rbacService *RBACService
}

// NewJWTService creates a new JWT service
func NewJWTService(config *Config) *JWTService {
	return &JWTService{
		config: config,
	}
}

// NewJWTServiceWithRBAC creates a new JWT service with RBAC support
func NewJWTServiceWithRBAC(config *Config, rbacService *RBACService) *JWTService {
	return &JWTService{
		config:      config,
		rbacService: rbacService,
	}
}

// GenerateTokens creates both access and refresh tokens
func (s *JWTService) GenerateTokens(user *User) (string, string, error) {
	// Generate access token
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}
	
	// Generate refresh token (longer expiry)
	refreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return "", "", err
	}
	
	return accessToken, refreshToken, nil
}

// generateAccessToken creates a JWT access token
func (s *JWTService) generateAccessToken(user *User) (string, error) {
	now := time.Now()
	expiresAt := now.Add(s.config.JWT.GetExpiry())
	
	claims := jwt.MapClaims{
		"user_id":      user.ID,
		"email":        user.Email,
		"slack_id":     user.SlackID,
		"workspace_id": user.WorkspaceID,
		"name":         user.Name,
		"type":         "access",
		"iat":          now.Unix(),
		"exp":          expiresAt.Unix(),
	}
	
	// Add RBAC claims if service is available
	if s.rbacService != nil {
		// Get user roles
		roles, err := s.rbacService.GetUserRoles(user.ID)
		if err == nil && len(roles) > 0 {
			roleNames := make([]string, len(roles))
			for i, role := range roles {
				roleNames[i] = role.ID
			}
			claims["roles"] = roleNames
		}
		
		// Get user permissions
		permissions, err := s.rbacService.GetUserPermissions(user.ID)
		if err == nil && len(permissions) > 0 {
			claims["permissions"] = permissions
		}
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWT.Secret))
}

// generateRefreshToken creates a JWT refresh token
func (s *JWTService) generateRefreshToken(user *User) (string, error) {
	now := time.Now()
	expiresAt := now.Add(30 * 24 * time.Hour) // 30 days
	
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"type":    "refresh",
		"iat":     now.Unix(),
		"exp":     expiresAt.Unix(),
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWT.Secret))
}

// ValidateToken validates and parses a JWT token
func (s *JWTService) ValidateToken(tokenString string) (*AuthToken, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWT.Secret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}
	
	// Check token type
	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "access" {
		return nil, fmt.Errorf("invalid token type")
	}
	
	authToken := &AuthToken{
		UserID:      getStringClaim(claims, "user_id"),
		Email:       getStringClaim(claims, "email"),
		SlackID:     getStringClaim(claims, "slack_id"),
		WorkspaceID: getStringClaim(claims, "workspace_id"),
		ExpiresAt:   int64(getFloatClaim(claims, "exp")),
		IssuedAt:    int64(getFloatClaim(claims, "iat")),
	}
	
	return authToken, nil
}

// RefreshToken validates a refresh token and generates new tokens
func (s *JWTService) RefreshToken(refreshToken string) (string, string, error) {
	token, err := jwt.Parse(refreshToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWT.Secret), nil
	})
	
	if err != nil {
		return "", "", err
	}
	
	if !token.Valid {
		return "", "", fmt.Errorf("invalid refresh token")
	}
	
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", fmt.Errorf("invalid token claims")
	}
	
	// Check token type
	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "refresh" {
		return "", "", fmt.Errorf("invalid token type")
	}
	
	// Create a user object from the refresh token claims
	user := &User{
		ID:    getStringClaim(claims, "user_id"),
		Email: getStringClaim(claims, "email"),
	}
	
	// Generate new tokens
	return s.GenerateTokens(user)
}

// Helper functions to extract claims
func getStringClaim(claims jwt.MapClaims, key string) string {
	if val, ok := claims[key].(string); ok {
		return val
	}
	return ""
}

func getFloatClaim(claims jwt.MapClaims, key string) float64 {
	if val, ok := claims[key].(float64); ok {
		return val
	}
	return 0
}