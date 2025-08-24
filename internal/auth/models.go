package auth

import (
	"time"
)

// User represents an authenticated user from Slack
type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	Name        string    `json:"name"`
	SlackID     string    `json:"slack_id"`
	WorkspaceID string    `json:"workspace_id"`
	Avatar      string    `json:"avatar,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Session represents an active user session
type Session struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// AuthToken represents the JWT token claims
type AuthToken struct {
	UserID      string   `json:"user_id"`
	Email       string   `json:"email"`
	SlackID     string   `json:"slack_id"`
	WorkspaceID string   `json:"workspace_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	ExpiresAt   int64    `json:"exp"`
	IssuedAt    int64    `json:"iat"`
}

// OAuthState represents the state during OAuth flow
type OAuthState struct {
	State       string    `json:"state"`
	Challenge   string    `json:"challenge"`
	Verifier    string    `json:"verifier"`
	RedirectURI string    `json:"redirect_uri"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	// App-specific fields for multi-app support
	AppID       string    `json:"app_id,omitempty"`       // Application identifier
	AppName     string    `json:"app_name,omitempty"`     // Display name for the app
	CallbackURL string    `json:"callback_url,omitempty"` // Where to send/POST token
	SuccessURL  string    `json:"success_url,omitempty"`  // Where to redirect after success
	LoginType   string    `json:"login_type,omitempty"`   // "web", "tui", or "" for auto-detect
}

// Role represents a user role in the system
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
}

// Permission represents a specific action that can be performed
type Permission struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Description string    `json:"description"`
}

// UserRole maps users to their roles
type UserRole struct {
	UserID    string    `json:"user_id"`
	RoleID    string    `json:"role_id"`
	GrantedBy string    `json:"granted_by"`
	GrantedAt time.Time `json:"granted_at"`
}

// AuthRequest represents an authentication request from the TUI
type AuthRequest struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
}

// AuthResponse represents the response after successful authentication
type AuthResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	User         User      `json:"user"`
	ExpiresAt    time.Time `json:"expires_at"`
}