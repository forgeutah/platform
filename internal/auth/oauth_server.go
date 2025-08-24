package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// OAuthServer handles the OAuth callback from Slack
type OAuthServer struct {
	config        *Config
	oauthConfig   *oauth2.Config
	states        map[string]*OAuthState
	statesMu      sync.RWMutex
	codes         map[string]*AuthCode
	codesMu       sync.RWMutex
	rbacService   *RBACService    // Optional RBAC service
	adminHandlers *AdminHandlers  // Optional admin handlers for user storage
}

// AuthCode represents a temporary auth code for the TUI
type AuthCode struct {
	Code        string    `json:"code"`
	State       string    `json:"state"`
	AccessToken string    `json:"-"`
	User        *User     `json:"user"`
	ExpiresAt   time.Time `json:"expires_at"`
	Claimed     bool      `json:"claimed"`
}

func NewOAuthServer(config *Config) *OAuthServer {
	return &OAuthServer{
		config: config,
		oauthConfig: &oauth2.Config{
			ClientID:     config.Slack.ClientID,
			ClientSecret: config.Slack.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://slack.com/oauth/v2/authorize",
				TokenURL: "https://slack.com/api/oauth.v2.access",
			},
			RedirectURL: config.Slack.RedirectURI,
			Scopes:      config.Slack.Scopes,
		},
		states: make(map[string]*OAuthState),
		codes:  make(map[string]*AuthCode),
	}
}

// SetRBACService sets the RBAC service for the OAuth server
func (s *OAuthServer) SetRBACService(rbacService *RBACService) {
	s.rbacService = rbacService
}

// SetAdminHandlers sets the admin handlers for user storage
func (s *OAuthServer) SetAdminHandlers(adminHandlers *AdminHandlers) {
	s.adminHandlers = adminHandlers
}

// StartAuthFlow initiates the OAuth flow
func (s *OAuthServer) StartAuthFlow() (*OAuthState, string, error) {
	return s.StartAuthFlowWithApp("", "", "", "")
}

// StartAuthFlowWithApp initiates the OAuth flow with app context
func (s *OAuthServer) StartAuthFlowWithApp(appID, appName, callbackURL, successURL string) (*OAuthState, string, error) {
	return s.StartAuthFlowWithAppAndType(appID, appName, callbackURL, successURL, "")
}

// StartAuthFlowWithAppAndType initiates the OAuth flow with app context and login type
func (s *OAuthServer) StartAuthFlowWithAppAndType(appID, appName, callbackURL, successURL, loginType string) (*OAuthState, string, error) {
	state := generateRandomString(32)
	verifier := generateRandomString(64)
	
	oauthState := &OAuthState{
		State:       state,
		Verifier:    verifier,
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(10 * time.Minute),
		AppID:       appID,
		AppName:     appName,
		CallbackURL: callbackURL,
		SuccessURL:  successURL,
		LoginType:   loginType,
	}
	
	s.statesMu.Lock()
	s.states[state] = oauthState
	s.statesMu.Unlock()
	
	// Clean up expired states
	go s.cleanupExpiredStates()
	
	// Build auth URL with optional team parameter
	authOptions := []oauth2.AuthCodeOption{
		oauth2.SetAuthURLParam("user_scope", "users:read,users:read.email"),
	}
	
	// Add team parameter if configured
	if s.config.Slack.TeamID != "" {
		authOptions = append(authOptions, oauth2.SetAuthURLParam("team", s.config.Slack.TeamID))
	}
	
	authURL := s.oauthConfig.AuthCodeURL(state, authOptions...)
	
	return oauthState, authURL, nil
}

// HandleCallback processes the OAuth callback from Slack
func (s *OAuthServer) HandleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	
	if code == "" || state == "" {
		s.renderError(w, "Missing code or state parameter")
		return
	}
	
	// Verify state
	s.statesMu.RLock()
	oauthState, exists := s.states[state]
	s.statesMu.RUnlock()
	
	if !exists || time.Now().After(oauthState.ExpiresAt) {
		s.renderError(w, "Invalid or expired state")
		return
	}
	
	// Exchange code for token
	ctx := context.Background()
	token, err := s.oauthConfig.Exchange(ctx, code)
	if err != nil {
		s.renderError(w, fmt.Sprintf("Failed to exchange code: %v", err))
		return
	}
	
	// Get user info from OAuth response
	// Slack OAuth v2 returns user info in the token extras
	user, err := s.getUserFromOAuthResponse(token)
	if err != nil {
		// Fallback to API call if user info not in response
		user, err = s.getUserFromSlack(token.AccessToken)
		if err != nil {
			s.renderError(w, fmt.Sprintf("Failed to get user info: %v", err))
			return
		}
	}
	
	// Generate a temporary code for the TUI
	authCode := &AuthCode{
		Code:        generateRandomString(16),
		State:       state,
		AccessToken: token.AccessToken,
		User:        user,
		ExpiresAt:   time.Now().Add(5 * time.Minute),
		Claimed:     false,
	}
	
	s.codesMu.Lock()
	s.codes[authCode.Code] = authCode
	s.codesMu.Unlock()
	
	// Store user in admin handlers if available
	if s.adminHandlers != nil {
		s.adminHandlers.StoreUser(user)
	}
	
	// Check if this is a new user and assign appropriate role
	if s.rbacService != nil {
		// Check if user has any roles
		existingRoles, _ := s.rbacService.GetUserRoles(user.ID)
		if len(existingRoles) == 0 {
			// Special case: Hardcoded super admin for Clint Berry
			if user.SlackID == "UC81JHDJ6" {
				s.rbacService.AssignRole(user.ID, "super_admin", "system")
			} else {
				// Assign default role for new users
				s.rbacService.AssignDefaultRole(user.ID)
			}
		}
	}
	
	// Generate JWT tokens (with RBAC claims if available)
	jwtService := NewJWTServiceWithRBAC(s.config, s.rbacService)
	accessToken, refreshToken, err := jwtService.GenerateTokens(user)
	if err != nil {
		s.renderError(w, fmt.Sprintf("Failed to generate tokens: %v", err))
		return
	}
	
	// Handle different callback scenarios based on app context
	handled := false
	
	// Determine login type based on parameters
	// LoginType can be: "web" (browser-based with cookies), "tui" (terminal UI), or "" (auto-detect)
	loginType := oauthState.LoginType
	if loginType == "" {
		// Auto-detect based on presence of redirect URL vs callback URL
		if oauthState.SuccessURL != "" && oauthState.CallbackURL == "" {
			loginType = "web"
		} else if oauthState.CallbackURL != "" {
			loginType = "tui"
		}
	}
	
	// Handle web-based logins (redirect with token in URL)
	if loginType == "web" && oauthState.SuccessURL != "" {
		// Redirect to success URL with token as query parameter
		redirectURL := fmt.Sprintf("%s?token=%s", oauthState.SuccessURL, accessToken)
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}
	
	// Handle TUI logins (POST callback or show code)
	if loginType == "tui" {
		// 1. If callback URL provided, try to POST token there
		if oauthState.CallbackURL != "" {
			if s.tryCallbackURL(oauthState.CallbackURL, authCode, accessToken, refreshToken) {
				handled = true
			}
		}
		
		// 2. Try to auto-detect TUI on localhost
		if !handled {
			handled = s.tryLocalCallback(authCode)
		}
		
		// Show success page with code for manual copy
		s.renderSuccessWithContext(w, authCode, accessToken, refreshToken, oauthState, handled)
		return
	}
	
	// Default behavior: if success URL provided, redirect with token in query
	if oauthState.SuccessURL != "" && !handled {
		redirectURL := fmt.Sprintf("%s?token=%s&code=%s", oauthState.SuccessURL, accessToken, authCode.Code)
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}
	
	// Otherwise show success page with manual copy option
	s.renderSuccessWithContext(w, authCode, accessToken, refreshToken, oauthState, handled)
}

// tryCallbackURL attempts to POST tokens to a specified callback URL
func (s *OAuthServer) tryCallbackURL(callbackURL string, authCode *AuthCode, accessToken, refreshToken string) bool {
	payload, _ := json.Marshal(map[string]interface{}{
		"code":          authCode.Code,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user":          authCode.User,
		"expires_at":    time.Now().Add(time.Duration(s.config.JWT.ExpiryHours) * time.Hour),
	})
	
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(callbackURL, "application/json", bytes.NewReader(payload))
	
	if err == nil && resp.StatusCode == http.StatusOK {
		resp.Body.Close()
		return true
	}
	
	if resp != nil {
		resp.Body.Close()
	}
	
	return false
}

// tryLocalCallback attempts to send the auth code to the local TUI
func (s *OAuthServer) tryLocalCallback(authCode *AuthCode) bool {
	// Try common TUI ports
	ports := []string{"8081", "8082", "8083"}
	
	for _, port := range ports {
		url := fmt.Sprintf("http://localhost:%s/auth/callback", port)
		
		payload, _ := json.Marshal(map[string]string{
			"code":  authCode.Code,
			"state": authCode.State,
		})
		
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Post(url, "application/json", bytes.NewReader(payload))
		
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return true
		}
		
		if resp != nil {
			resp.Body.Close()
		}
	}
	
	return false
}

// ExchangeCode exchanges a temporary code for user info and tokens
func (s *OAuthServer) ExchangeCode(code string) (*AuthCode, error) {
	s.codesMu.Lock()
	defer s.codesMu.Unlock()
	
	authCode, exists := s.codes[code]
	if !exists {
		return nil, fmt.Errorf("invalid code")
	}
	
	if authCode.Claimed {
		return nil, fmt.Errorf("code already claimed")
	}
	
	if time.Now().After(authCode.ExpiresAt) {
		delete(s.codes, code)
		return nil, fmt.Errorf("code expired")
	}
	
	authCode.Claimed = true
	return authCode, nil
}

// renderSuccess renders the success page with the auth code (legacy)
func (s *OAuthServer) renderSuccess(w http.ResponseWriter, authCode *AuthCode, localSuccess bool) {
	s.renderSuccessWithContext(w, authCode, "", "", nil, localSuccess)
}

// renderSuccessWithContext renders the success page with full context
func (s *OAuthServer) renderSuccessWithContext(w http.ResponseWriter, authCode *AuthCode, accessToken, refreshToken string, state *OAuthState, handled bool) {
	data := struct {
		Code         string
		User         *User
		LocalSuccess bool
		AccessToken  string
		RefreshToken string
		AppName      string
		ShowTokens   bool
	}{
		Code:         authCode.Code,
		User:         authCode.User,
		LocalSuccess: handled,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		AppName:      "",
		ShowTokens:   accessToken != "" && refreshToken != "",
	}
	
	if state != nil {
		data.AppName = state.AppName
	}
	
	w.Header().Set("Content-Type", "text/html")
	SuccessPageTemplate.Execute(w, data)
}

// renderError renders an error page
func (s *OAuthServer) renderError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusBadRequest)
	ErrorPageTemplate.Execute(w, message)
}

// cleanupExpiredStates removes expired states from memory
func (s *OAuthServer) cleanupExpiredStates() {
	s.statesMu.Lock()
	defer s.statesMu.Unlock()
	
	now := time.Now()
	for state, oauthState := range s.states {
		if now.After(oauthState.ExpiresAt) {
			delete(s.states, state)
		}
	}
	
	s.codesMu.Lock()
	defer s.codesMu.Unlock()
	
	for code, authCode := range s.codes {
		if now.After(authCode.ExpiresAt) {
			delete(s.codes, code)
		}
	}
}

func generateRandomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:length]
}