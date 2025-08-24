package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/pkg/browser"
)

// TUIAuthClient handles authentication for the TUI application
type TUIAuthClient struct {
	config       *Config
	server       *http.Server
	authCode     chan *AuthCode
	authError    chan error
	authServerURL string // URL of your hosted auth server
}

// NewTUIAuthClient creates a new TUI authentication client
func NewTUIAuthClient(config *Config, authServerURL string) *TUIAuthClient {
	return &TUIAuthClient{
		config:        config,
		authCode:      make(chan *AuthCode, 1),
		authError:     make(chan error, 1),
		authServerURL: authServerURL,
	}
}

// StartLocalServer starts a local HTTP server to receive the auth callback
func (c *TUIAuthClient) StartLocalServer(port string) error {
	router := mux.NewRouter()
	router.HandleFunc("/auth/callback", c.handleCallback).Methods("POST")
	router.HandleFunc("/health", c.handleHealth).Methods("GET")
	
	c.server = &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: router,
	}
	
	go func() {
		if err := c.server.ListenAndServe(); err != http.ErrServerClosed {
			c.authError <- fmt.Errorf("local server error: %w", err)
		}
	}()
	
	// Give the server a moment to start
	time.Sleep(100 * time.Millisecond)
	
	return nil
}

// handleCallback receives the auth code from the hosted server
func (c *TUIAuthClient) handleCallback(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	// Exchange the code with the auth server
	authCode, err := c.exchangeCodeWithServer(payload.Code)
	if err != nil {
		c.authError <- err
		http.Error(w, "Failed to exchange code", http.StatusInternalServerError)
		return
	}
	
	c.authCode <- authCode
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// handleHealth provides a health check endpoint
func (c *TUIAuthClient) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// Authenticate initiates the authentication flow
func (c *TUIAuthClient) Authenticate() (*AuthResponse, error) {
	// Start local server on available ports
	ports := []string{"8081", "8082", "8083"}
	var serverStarted bool
	var selectedPort string
	
	for _, port := range ports {
		if err := c.StartLocalServer(port); err == nil {
			serverStarted = true
			selectedPort = port
			break
		}
	}
	
	if !serverStarted {
		return nil, fmt.Errorf("failed to start local server")
	}
	
	defer c.server.Shutdown(context.Background())
	
	// Build login URL with app parameters for TUI login
	loginURL := fmt.Sprintf("%s/login?app_id=forge-cli&app_name=Forge%%20CLI&callback=http://localhost:%s/auth/callback&login_type=tui", 
		c.authServerURL, selectedPort)
	
	fmt.Printf("\n🔐 Opening Forge Utah authentication portal...\n")
	fmt.Printf("If browser doesn't open, visit:\n%s\n\n", loginURL)
	
	// Open browser to the login page
	browser.OpenURL(loginURL)
	
	// Show instructions for manual code entry
	fmt.Printf("Waiting for authentication (timeout: 5 minutes)...\n")
	fmt.Printf("\nIf automatic detection fails, you'll receive a code to paste here.\n")
	fmt.Printf("Listening on port %s for automatic callback...\n\n", selectedPort)
	
	// Wait for either automatic callback or manual code entry
	return c.waitForAuth("")
}

// waitForAuth waits for authentication to complete
func (c *TUIAuthClient) waitForAuth(state string) (*AuthResponse, error) {
	timeout := time.After(5 * time.Minute)
	
	select {
	case authCode := <-c.authCode:
		// Automatic callback received
		return c.createAuthResponse(authCode)
		
	case err := <-c.authError:
		return nil, err
		
	case <-timeout:
		return nil, fmt.Errorf("authentication timeout")
	}
}

// AuthenticateWithCode allows manual code entry
func (c *TUIAuthClient) AuthenticateWithCode(code string) (*AuthResponse, error) {
	authCode, err := c.exchangeCodeWithServer(code)
	if err != nil {
		return nil, err
	}
	
	return c.createAuthResponse(authCode)
}


// exchangeCodeWithServer exchanges a code with the auth server
func (c *TUIAuthClient) exchangeCodeWithServer(code string) (*AuthCode, error) {
	payload, _ := json.Marshal(map[string]string{"code": code})
	
	resp, err := http.Post(
		fmt.Sprintf("%s/auth/exchange", c.authServerURL),
		"application/json",
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("exchange failed: %s", string(body))
	}
	
	var authCode AuthCode
	if err := json.NewDecoder(resp.Body).Decode(&authCode); err != nil {
		return nil, err
	}
	
	return &authCode, nil
}

// createAuthResponse creates the final auth response with JWT
func (c *TUIAuthClient) createAuthResponse(authCode *AuthCode) (*AuthResponse, error) {
	// In a real implementation, the JWT would be generated server-side
	// For now, we'll return the user info
	return &AuthResponse{
		Token:        "jwt-token-placeholder", // This should come from the server
		RefreshToken: "refresh-token-placeholder",
		User:         *authCode.User,
		ExpiresAt:    time.Now().Add(time.Duration(c.config.JWT.ExpiryHours) * time.Hour),
	}, nil
}