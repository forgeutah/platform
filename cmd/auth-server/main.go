package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/forgeutah/forge-platform/internal/auth"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

type Server struct {
	oauthServer   *auth.OAuthServer
	rbacService   *auth.RBACService
	rbacHandlers  *auth.RBACHandlers
	adminHandlers *auth.AdminHandlers
	config        *auth.Config
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	
	// Load configuration
	config, err := auth.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	
	// Create RBAC service
	rbacService, err := auth.NewRBACService(config)
	if err != nil {
		log.Printf("Warning: RBAC service initialization failed: %v", err)
		log.Println("Running without RBAC support")
	}
	
	// Create JWT service with RBAC
	jwtService := auth.NewJWTServiceWithRBAC(config, rbacService)
	
	// Create RBAC handlers
	var rbacHandlers *auth.RBACHandlers
	if rbacService != nil {
		rbacHandlers = auth.NewRBACHandlers(rbacService, jwtService, config)
	}
	
	// Create admin handlers
	var adminHandlers *auth.AdminHandlers
	if rbacService != nil {
		adminHandlers = auth.NewAdminHandlers(rbacService, jwtService, config)
	}
	
	// Create OAuth server
	oauthServer := auth.NewOAuthServer(config)
	if rbacService != nil {
		oauthServer.SetRBACService(rbacService)
	}
	if adminHandlers != nil {
		oauthServer.SetAdminHandlers(adminHandlers)
	}
	
	server := &Server{
		oauthServer:   oauthServer,
		rbacService:   rbacService,
		rbacHandlers:  rbacHandlers,
		adminHandlers: adminHandlers,
		config:        config,
	}
	
	// Setup routes
	router := mux.NewRouter()
	
	// OAuth endpoints
	router.HandleFunc("/", server.handleLoginPage).Methods("GET")
	router.HandleFunc("/login", server.handleLoginPage).Methods("GET")
	router.HandleFunc("/auth/start", server.handleAuthStart).Methods("GET")
	router.HandleFunc("/callback", server.oauthServer.HandleCallback).Methods("GET")
	router.HandleFunc("/auth/exchange", server.handleExchange).Methods("POST")
	
	// Health check
	router.HandleFunc("/health", server.handleHealth).Methods("GET")
	
	// RBAC endpoints (if RBAC is enabled)
	if server.rbacHandlers != nil {
		// Authorization endpoints
		router.HandleFunc("/auth/check", server.rbacHandlers.HandleCheckPermission).Methods("POST")
		router.HandleFunc("/auth/roles", server.rbacHandlers.HandleGetUserRoles).Methods("GET")
		router.HandleFunc("/auth/permissions", server.rbacHandlers.HandleGetUserPermissions).Methods("GET")
		
		// Admin API endpoints
		router.HandleFunc("/admin/roles", server.rbacHandlers.HandleGetAllRoles).Methods("GET")
		router.HandleFunc("/admin/permissions", server.rbacHandlers.HandleGetAllPermissions).Methods("GET")
		router.HandleFunc("/admin/users/{user_id}/roles", server.rbacHandlers.HandleAssignRole).Methods("POST")
		router.HandleFunc("/admin/users/{user_id}/roles/{role_id}", server.rbacHandlers.HandleRemoveRole).Methods("DELETE")
		router.HandleFunc("/admin/users/{user_id}/roles", server.rbacHandlers.HandleGetUserRoles).Methods("GET")
	}
	
	// Admin portal endpoints
	if server.adminHandlers != nil {
		router.HandleFunc("/admin", server.adminHandlers.HandleAdminPortal).Methods("GET")
		router.HandleFunc("/admin/api/users", server.adminHandlers.HandleGetAllUsers).Methods("GET")
		router.HandleFunc("/logout", server.adminHandlers.HandleLogout).Methods("GET")
	}
	
	// CORS middleware for local TUI access
	router.Use(corsMiddleware)
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	
	log.Printf("🚀 Auth server starting on port %s", port)
	log.Printf("📝 Configure Slack OAuth redirect URL to: %s/callback", getServerURL())
	
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// handleAuthStart initiates the OAuth flow
func (s *Server) handleAuthStart(w http.ResponseWriter, r *http.Request) {
	state, authURL, err := s.oauthServer.StartAuthFlow()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to start auth: %v", err), http.StatusInternalServerError)
		return
	}
	
	response := map[string]string{
		"auth_url": authURL,
		"state":    state.State,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleExchange exchanges a temporary code for user info
func (s *Server) handleExchange(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Code string `json:"code"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	authCode, err := s.oauthServer.ExchangeCode(request.Code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Generate JWT token
	jwtService := auth.NewJWTService(s.config)
	token, refreshToken, err := jwtService.GenerateTokens(authCode.User)
	if err != nil {
		http.Error(w, "Failed to generate tokens", http.StatusInternalServerError)
		return
	}
	
	response := auth.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         *authCode.User,
		ExpiresAt:    time.Now().Add(time.Duration(s.config.JWT.ExpiryHours) * time.Hour),
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleHealth provides a health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"service": "forge-auth-server",
	})
}

// handleLoginPage serves the terminal-themed login page
func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	// Extract query parameters for app context
	appID := r.URL.Query().Get("app_id")
	appName := r.URL.Query().Get("app_name")
	callbackURL := r.URL.Query().Get("callback")
	successURL := r.URL.Query().Get("redirect_uri")
	loginType := r.URL.Query().Get("login_type")
	
	// Default app name if not provided
	if appName == "" && appID != "" {
		appName = appID
	}
	if appName == "" {
		appName = "Forge Application"
	}
	
	// Generate auth URL with app context
	state, authURL, err := s.oauthServer.StartAuthFlowWithAppAndType(appID, appName, callbackURL, successURL, loginType)
	if err != nil {
		http.Error(w, "Failed to initialize authentication", http.StatusInternalServerError)
		return
	}
	
	// Store the state for later reference if needed
	_ = state
	
	w.Header().Set("Content-Type", "text/html")
	auth.LoginPageTemplate.Execute(w, map[string]interface{}{
		"AuthURL": authURL,
		"AppName": appName,
	})
}

// corsMiddleware adds CORS headers for local development
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// getServerURL returns the server's public URL
func getServerURL() string {
	url := os.Getenv("SERVER_URL")
	if url == "" {
		url = "http://localhost:3000"
	}
	return url
}