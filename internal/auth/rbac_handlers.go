package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/golang-jwt/jwt/v5"
)

// RBACHandlers provides HTTP handlers for RBAC operations
type RBACHandlers struct {
	rbacService *RBACService
	jwtService  *JWTService
	config      *Config
}

// NewRBACHandlers creates new RBAC handlers
func NewRBACHandlers(rbacService *RBACService, jwtService *JWTService, config *Config) *RBACHandlers {
	return &RBACHandlers{
		rbacService: rbacService,
		jwtService:  jwtService,
		config:      config,
	}
}

// CheckPermissionRequest represents a permission check request
type CheckPermissionRequest struct {
	Token    string `json:"token,omitempty"`
	UserID   string `json:"user_id,omitempty"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
}

// CheckPermissionResponse represents a permission check response
type CheckPermissionResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

// HandleCheckPermission handles permission check requests
func (h *RBACHandlers) HandleCheckPermission(w http.ResponseWriter, r *http.Request) {
	var req CheckPermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	// Get user ID from token or request
	userID := req.UserID
	if userID == "" && req.Token != "" {
		// Extract user ID from token
		token, err := h.jwtService.ValidateToken(req.Token)
		if err != nil {
			respondJSON(w, http.StatusUnauthorized, CheckPermissionResponse{
				Allowed: false,
				Reason:  "Invalid or expired token",
			})
			return
		}
		userID = token.UserID
	}
	
	// If still no user ID, check Authorization header
	if userID == "" {
		userID = h.getUserIDFromAuthHeader(r)
	}
	
	if userID == "" {
		respondJSON(w, http.StatusBadRequest, CheckPermissionResponse{
			Allowed: false,
			Reason:  "User identification required",
		})
		return
	}
	
	// Check permission
	allowed, err := h.rbacService.CheckPermission(userID, req.Resource, req.Action)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, CheckPermissionResponse{
			Allowed: false,
			Reason:  "Permission check failed",
		})
		return
	}
	
	response := CheckPermissionResponse{
		Allowed: allowed,
	}
	
	if !allowed {
		response.Reason = "Permission denied"
	}
	
	respondJSON(w, http.StatusOK, response)
}

// HandleGetUserRoles returns the roles assigned to a user
func (h *RBACHandlers) HandleGetUserRoles(w http.ResponseWriter, r *http.Request) {
	userID := h.getUserIDFromAuthHeader(r)
	if userID == "" {
		// Try to get from URL parameter
		vars := mux.Vars(r)
		userID = vars["user_id"]
	}
	
	if userID == "" {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}
	
	roles, err := h.rbacService.GetUserRoles(userID)
	if err != nil {
		http.Error(w, "Failed to get user roles", http.StatusInternalServerError)
		return
	}
	
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user_id": userID,
		"roles":   roles,
	})
}

// HandleGetUserPermissions returns the permissions for a user
func (h *RBACHandlers) HandleGetUserPermissions(w http.ResponseWriter, r *http.Request) {
	userID := h.getUserIDFromAuthHeader(r)
	if userID == "" {
		// Try to get from URL parameter
		vars := mux.Vars(r)
		userID = vars["user_id"]
	}
	
	if userID == "" {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}
	
	permissions, err := h.rbacService.GetUserPermissions(userID)
	if err != nil {
		http.Error(w, "Failed to get user permissions", http.StatusInternalServerError)
		return
	}
	
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":     userID,
		"permissions": permissions,
	})
}

// HandleAssignRole assigns a role to a user (admin only)
func (h *RBACHandlers) HandleAssignRole(w http.ResponseWriter, r *http.Request) {
	// Check if requester is admin
	requesterID := h.getUserIDFromAuthHeader(r)
	if requesterID == "" {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	
	// Check admin permission
	isAdmin, _ := h.rbacService.CheckPermission(requesterID, "users", "write")
	if !isAdmin {
		http.Error(w, "Admin access required", http.StatusForbidden)
		return
	}
	
	vars := mux.Vars(r)
	userID := vars["user_id"]
	
	var req struct {
		RoleID string `json:"role_id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	if err := h.rbacService.AssignRole(userID, req.RoleID, requesterID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "success",
		"message": "Role assigned successfully",
	})
}

// HandleRemoveRole removes a role from a user (admin only)
func (h *RBACHandlers) HandleRemoveRole(w http.ResponseWriter, r *http.Request) {
	// Check if requester is admin
	requesterID := h.getUserIDFromAuthHeader(r)
	if requesterID == "" {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	
	// Check admin permission
	isAdmin, _ := h.rbacService.CheckPermission(requesterID, "users", "write")
	if !isAdmin {
		http.Error(w, "Admin access required", http.StatusForbidden)
		return
	}
	
	vars := mux.Vars(r)
	userID := vars["user_id"]
	roleID := vars["role_id"]
	
	if err := h.rbacService.RemoveRole(userID, roleID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "success",
		"message": "Role removed successfully",
	})
}

// HandleGetAllRoles returns all available roles
func (h *RBACHandlers) HandleGetAllRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.rbacService.GetAllRoles()
	if err != nil {
		http.Error(w, "Failed to get roles", http.StatusInternalServerError)
		return
	}
	
	respondJSON(w, http.StatusOK, roles)
}

// HandleGetAllPermissions returns all available permissions
func (h *RBACHandlers) HandleGetAllPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.rbacService.GetAllPermissions()
	if err != nil {
		http.Error(w, "Failed to get permissions", http.StatusInternalServerError)
		return
	}
	
	respondJSON(w, http.StatusOK, permissions)
}

// getUserIDFromAuthHeader extracts user ID from Authorization header
func (h *RBACHandlers) getUserIDFromAuthHeader(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	
	// Extract Bearer token
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}
	
	// Validate token and extract user ID
	token, err := h.jwtService.ValidateToken(parts[1])
	if err != nil {
		return ""
	}
	
	return token.UserID
}

// getUserIDFromToken extracts user ID from a JWT token string
func (h *RBACHandlers) getUserIDFromToken(tokenString string) string {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(h.config.JWT.Secret), nil
	})
	
	if err != nil || !token.Valid {
		return ""
	}
	
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return ""
	}
	
	userID, ok := claims["user_id"].(string)
	if !ok {
		return ""
	}
	
	return userID
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}