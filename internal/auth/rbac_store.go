package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// RBACStore handles persistence of RBAC data
// For now, using JSON files. Can be replaced with a database later.
type RBACStore struct {
	mu          sync.RWMutex
	dataPath    string
	roles       map[string]*Role
	permissions map[string]*Permission
	userRoles   map[string][]string // userID -> roleIDs
}

// NewRBACStore creates a new RBAC store
func NewRBACStore(dataPath string) (*RBACStore, error) {
	store := &RBACStore{
		dataPath:    dataPath,
		roles:       make(map[string]*Role),
		permissions: make(map[string]*Permission),
		userRoles:   make(map[string][]string),
	}
	
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}
	
	// Load existing data
	if err := store.load(); err != nil {
		// If no data exists, initialize with defaults
		store.initializeDefaults()
		if err := store.save(); err != nil {
			return nil, fmt.Errorf("failed to save initial data: %w", err)
		}
	}
	
	return store, nil
}

// initializeDefaults sets up default roles and permissions for Forge Utah
func (s *RBACStore) initializeDefaults() {
	// Define permissions
	permissions := []Permission{
		// Content management
		{ID: "content:read", Name: "View Content", Resource: "content", Action: "read", Description: "View public content and discussions"},
		{ID: "content:write", Name: "Create Content", Resource: "content", Action: "write", Description: "Create posts, comments, and discussions"},
		{ID: "content:moderate", Name: "Moderate Content", Resource: "content", Action: "moderate", Description: "Edit or remove any content, ban users"},
		
		// Meetup management
		{ID: "meetups:read", Name: "View Meetups", Resource: "meetups", Action: "read", Description: "View meetup information"},
		{ID: "meetups:create", Name: "Create Meetups", Resource: "meetups", Action: "create", Description: "Create and schedule meetups"},
		{ID: "meetups:manage", Name: "Manage Meetups", Resource: "meetups", Action: "manage", Description: "Edit, cancel, manage all meetups"},
		{ID: "meetups:rsvp", Name: "RSVP to Meetups", Resource: "meetups", Action: "rsvp", Description: "RSVP to meetup events"},
		
		// User management
		{ID: "users:read", Name: "View Users", Resource: "users", Action: "read", Description: "View user profiles"},
		{ID: "users:write", Name: "Edit Users", Resource: "users", Action: "write", Description: "Edit user accounts and roles"},
		{ID: "users:verify", Name: "Verify Users", Resource: "users", Action: "verify", Description: "Mark users as verified members"},
		{ID: "users:ban", Name: "Ban Users", Resource: "users", Action: "ban", Description: "Ban or suspend user accounts"},
		
		// Project management
		{ID: "projects:read", Name: "View Projects", Resource: "projects", Action: "read", Description: "View project information"},
		{ID: "projects:write", Name: "Edit Projects", Resource: "projects", Action: "write", Description: "Create and modify projects"},
		{ID: "projects:delete", Name: "Delete Projects", Resource: "projects", Action: "delete", Description: "Remove projects"},
		
		// Settings
		{ID: "settings:read", Name: "View Settings", Resource: "settings", Action: "read", Description: "View system settings"},
		{ID: "settings:write", Name: "Edit Settings", Resource: "settings", Action: "write", Description: "Modify system settings"},
		
		// Admin
		{ID: "admin:all", Name: "Full Admin", Resource: "admin", Action: "all", Description: "Full administrative access"},
		{ID: "admin:logs", Name: "View Logs", Resource: "admin", Action: "logs", Description: "View system logs and audit trail"},
		{ID: "admin:analytics", Name: "View Analytics", Resource: "admin", Action: "analytics", Description: "View analytics and reports"},
	}
	
	for _, perm := range permissions {
		s.permissions[perm.ID] = &perm
	}
	
	// Define roles with permissions
	now := time.Now()
	
	// Viewer - Default role for new users
	s.roles["viewer"] = &Role{
		ID:          "viewer",
		Name:        "Viewer",
		Description: "Basic read-only access to public content",
		Permissions: []string{
			"content:read",
			"meetups:read",
			"projects:read",
		},
		CreatedAt: now,
	}
	
	// Verified - Verified community members
	s.roles["verified"] = &Role{
		ID:          "verified",
		Name:        "Verified Member",
		Description: "Verified members can participate in discussions and RSVP to events",
		Permissions: []string{
			"content:read",
			"content:write",
			"meetups:read",
			"meetups:rsvp",
			"projects:read",
			"users:read",
		},
		CreatedAt: now,
	}
	
	// Moderator - Community moderators
	s.roles["moderator"] = &Role{
		ID:          "moderator",
		Name:        "Moderator",
		Description: "Moderators can manage content and help maintain community standards",
		Permissions: []string{
			"content:read",
			"content:write",
			"content:moderate",
			"meetups:read",
			"meetups:rsvp",
			"projects:read",
			"users:read",
			"users:ban",
		},
		CreatedAt: now,
	}
	
	// Meetup Organizer - Can create and manage meetups
	s.roles["meetup_organizer"] = &Role{
		ID:          "meetup_organizer",
		Name:        "Meetup Organizer",
		Description: "Organizers can create and manage community meetups",
		Permissions: []string{
			"content:read",
			"content:write",
			"meetups:read",
			"meetups:create",
			"meetups:manage",
			"meetups:rsvp",
			"projects:read",
			"users:read",
			"admin:analytics", // View meetup analytics
		},
		CreatedAt: now,
	}
	
	// Admin - Organization administrators
	s.roles["admin"] = &Role{
		ID:          "admin",
		Name:        "Administrator",
		Description: "Administrators can manage users, projects, and organization settings",
		Permissions: []string{
			"content:read",
			"content:write",
			"content:moderate",
			"meetups:read",
			"meetups:create",
			"meetups:manage",
			"meetups:rsvp",
			"projects:read",
			"projects:write",
			"projects:delete",
			"users:read",
			"users:write",
			"users:verify",
			"users:ban",
			"settings:read",
			"settings:write",
			"admin:logs",
			"admin:analytics",
		},
		CreatedAt: now,
	}
	
	// Super Admin - Full system access
	s.roles["super_admin"] = &Role{
		ID:          "super_admin",
		Name:        "Super Administrator",
		Description: "Full system access with all permissions",
		Permissions: []string{"admin:all"},
		CreatedAt:   now,
	}
}

// GetRole retrieves a role by ID
func (s *RBACStore) GetRole(roleID string) (*Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	role, exists := s.roles[roleID]
	if !exists {
		return nil, fmt.Errorf("role not found: %s", roleID)
	}
	
	return role, nil
}

// GetAllRoles returns all roles
func (s *RBACStore) GetAllRoles() ([]*Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	roles := make([]*Role, 0, len(s.roles))
	for _, role := range s.roles {
		roles = append(roles, role)
	}
	
	return roles, nil
}

// GetPermission retrieves a permission by ID
func (s *RBACStore) GetPermission(permID string) (*Permission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	perm, exists := s.permissions[permID]
	if !exists {
		return nil, fmt.Errorf("permission not found: %s", permID)
	}
	
	return perm, nil
}

// GetAllPermissions returns all permissions
func (s *RBACStore) GetAllPermissions() ([]*Permission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	perms := make([]*Permission, 0, len(s.permissions))
	for _, perm := range s.permissions {
		perms = append(perms, perm)
	}
	
	return perms, nil
}

// AssignRole assigns a role to a user
func (s *RBACStore) AssignRole(userID, roleID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Verify role exists
	if _, exists := s.roles[roleID]; !exists {
		return fmt.Errorf("role not found: %s", roleID)
	}
	
	// Check if user already has this role
	userRoles := s.userRoles[userID]
	for _, r := range userRoles {
		if r == roleID {
			return nil // Already assigned
		}
	}
	
	// Assign the role
	s.userRoles[userID] = append(userRoles, roleID)
	
	// Save changes
	return s.save()
}

// RemoveRole removes a role from a user
func (s *RBACStore) RemoveRole(userID, roleID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	userRoles := s.userRoles[userID]
	newRoles := make([]string, 0, len(userRoles))
	
	for _, r := range userRoles {
		if r != roleID {
			newRoles = append(newRoles, r)
		}
	}
	
	if len(newRoles) == 0 {
		delete(s.userRoles, userID)
	} else {
		s.userRoles[userID] = newRoles
	}
	
	// Save changes
	return s.save()
}

// GetUserRoles returns all roles assigned to a user
func (s *RBACStore) GetUserRoles(userID string) ([]*Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	roleIDs := s.userRoles[userID]
	roles := make([]*Role, 0, len(roleIDs))
	
	for _, roleID := range roleIDs {
		if role, exists := s.roles[roleID]; exists {
			roles = append(roles, role)
		}
	}
	
	return roles, nil
}

// GetUserPermissions returns all permissions for a user based on their roles
func (s *RBACStore) GetUserPermissions(userID string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	permSet := make(map[string]bool)
	
	// Collect permissions from all user roles
	for _, roleID := range s.userRoles[userID] {
		if role, exists := s.roles[roleID]; exists {
			// Special handling for admin:all
			if contains(role.Permissions, "admin:all") {
				// Return all permissions
				allPerms := make([]string, 0, len(s.permissions))
				for permID := range s.permissions {
					allPerms = append(allPerms, permID)
				}
				return allPerms, nil
			}
			
			for _, perm := range role.Permissions {
				permSet[perm] = true
			}
		}
	}
	
	// Convert set to slice
	permissions := make([]string, 0, len(permSet))
	for perm := range permSet {
		permissions = append(permissions, perm)
	}
	
	return permissions, nil
}

// HasPermission checks if a user has a specific permission
func (s *RBACStore) HasPermission(userID, resource, action string) (bool, error) {
	permissions, err := s.GetUserPermissions(userID)
	if err != nil {
		return false, err
	}
	
	requiredPerm := fmt.Sprintf("%s:%s", resource, action)
	
	for _, perm := range permissions {
		if perm == requiredPerm || perm == "admin:all" {
			return true, nil
		}
		// Check for wildcard permissions
		if perm == fmt.Sprintf("%s:*", resource) {
			return true, nil
		}
	}
	
	return false, nil
}

// save persists the RBAC data to disk
func (s *RBACStore) save() error {
	data := map[string]interface{}{
		"roles":       s.roles,
		"permissions": s.permissions,
		"userRoles":   s.userRoles,
	}
	
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal RBAC data: %w", err)
	}
	
	filePath := fmt.Sprintf("%s/rbac.json", s.dataPath)
	if err := os.WriteFile(filePath, bytes, 0644); err != nil {
		return fmt.Errorf("failed to write RBAC data: %w", err)
	}
	
	return nil
}

// load reads RBAC data from disk
func (s *RBACStore) load() error {
	filePath := fmt.Sprintf("%s/rbac.json", s.dataPath)
	
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no RBAC data found")
		}
		return fmt.Errorf("failed to read RBAC data: %w", err)
	}
	
	var data map[string]interface{}
	if err := json.Unmarshal(bytes, &data); err != nil {
		return fmt.Errorf("failed to unmarshal RBAC data: %w", err)
	}
	
	// Load roles
	if rolesData, ok := data["roles"].(map[string]interface{}); ok {
		for id, roleData := range rolesData {
			roleBytes, _ := json.Marshal(roleData)
			var role Role
			if err := json.Unmarshal(roleBytes, &role); err == nil {
				s.roles[id] = &role
			}
		}
	}
	
	// Load permissions
	if permsData, ok := data["permissions"].(map[string]interface{}); ok {
		for id, permData := range permsData {
			permBytes, _ := json.Marshal(permData)
			var perm Permission
			if err := json.Unmarshal(permBytes, &perm); err == nil {
				s.permissions[id] = &perm
			}
		}
	}
	
	// Load user roles
	if userRolesData, ok := data["userRoles"].(map[string]interface{}); ok {
		for userID, rolesData := range userRolesData {
			if rolesList, ok := rolesData.([]interface{}); ok {
				roles := make([]string, 0, len(rolesList))
				for _, r := range rolesList {
					if roleStr, ok := r.(string); ok {
						roles = append(roles, roleStr)
					}
				}
				s.userRoles[userID] = roles
			}
		}
	}
	
	return nil
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}