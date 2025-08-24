package auth

import (
	"fmt"
	"sync"

	"github.com/casbin/casbin/v2"
)

// RBACService handles all RBAC operations
type RBACService struct {
	store    *RBACStore
	enforcer *casbin.Enforcer
	mu       sync.RWMutex
}

// NewRBACService creates a new RBAC service
func NewRBACService(config *Config) (*RBACService, error) {
	// Initialize the store
	store, err := NewRBACStore("./data/rbac")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize RBAC store: %w", err)
	}
	
	// Initialize Casbin enforcer
	modelPath := "./config/auth_model.conf"
	if config.Casbin.ModelPath != "" {
		modelPath = config.Casbin.ModelPath
	}
	
	// Use in-memory adapter instead of file adapter to avoid empty path error
	enforcer, err := casbin.NewEnforcer(modelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Casbin enforcer: %w", err)
	}
	
	service := &RBACService{
		store:    store,
		enforcer: enforcer,
	}
	
	// Sync policies from store to Casbin
	if err := service.syncPolicies(); err != nil {
		return nil, fmt.Errorf("failed to sync policies: %w", err)
	}
	
	return service, nil
}

// syncPolicies syncs the role and permission data from store to Casbin
func (s *RBACService) syncPolicies() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Clear existing policies
	s.enforcer.ClearPolicy()
	
	// Get all roles from store
	roles, err := s.store.GetAllRoles()
	if err != nil {
		return err
	}
	
	// Add policies for each role's permissions
	for _, role := range roles {
		for _, permID := range role.Permissions {
			perm, err := s.store.GetPermission(permID)
			if err != nil {
				continue // Skip if permission not found
			}
			
			// Add policy: role can perform action on resource
			s.enforcer.AddPolicy(role.ID, perm.Resource, perm.Action)
		}
	}
	
	// Sync user-role assignments
	// This would typically come from a database
	// For now, we'll manage it through the store
	
	// Don't save policy since we're using in-memory storage
	return nil
}

// CheckPermission checks if a user has permission to perform an action on a resource
func (s *RBACService) CheckPermission(userID, resource, action string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// First check using the store (includes admin:all handling)
	hasPermission, err := s.store.HasPermission(userID, resource, action)
	if err != nil {
		return false, err
	}
	
	if hasPermission {
		return true, nil
	}
	
	// Also check with Casbin for role-based permissions
	// Get user's roles
	userRoles, err := s.store.GetUserRoles(userID)
	if err != nil {
		return false, err
	}
	
	// Check each role with Casbin
	for _, role := range userRoles {
		allowed, err := s.enforcer.Enforce(role.ID, resource, action)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}
	
	return false, nil
}

// AssignRole assigns a role to a user
func (s *RBACService) AssignRole(userID, roleID, grantedBy string) error {
	// Assign in store
	if err := s.store.AssignRole(userID, roleID); err != nil {
		return err
	}
	
	// Add to Casbin
	s.mu.Lock()
	defer s.mu.Unlock()
	
	_, err := s.enforcer.AddGroupingPolicy(userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to add grouping policy: %w", err)
	}
	
	return s.enforcer.SavePolicy()
}

// RemoveRole removes a role from a user
func (s *RBACService) RemoveRole(userID, roleID string) error {
	// Remove from store
	if err := s.store.RemoveRole(userID, roleID); err != nil {
		return err
	}
	
	// Remove from Casbin
	s.mu.Lock()
	defer s.mu.Unlock()
	
	_, err := s.enforcer.RemoveGroupingPolicy(userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to remove grouping policy: %w", err)
	}
	
	return s.enforcer.SavePolicy()
}

// GetUserRoles returns all roles assigned to a user
func (s *RBACService) GetUserRoles(userID string) ([]*Role, error) {
	return s.store.GetUserRoles(userID)
}

// GetUserPermissions returns all permissions for a user
func (s *RBACService) GetUserPermissions(userID string) ([]string, error) {
	return s.store.GetUserPermissions(userID)
}

// GetAllRoles returns all available roles
func (s *RBACService) GetAllRoles() ([]*Role, error) {
	return s.store.GetAllRoles()
}

// GetAllPermissions returns all available permissions
func (s *RBACService) GetAllPermissions() ([]*Permission, error) {
	return s.store.GetAllPermissions()
}

// CreateRole creates a new role
func (s *RBACService) CreateRole(role *Role) error {
	// This would typically be an admin operation
	// For now, we'll keep roles predefined
	return fmt.Errorf("dynamic role creation not yet implemented")
}

// UpdateRole updates an existing role
func (s *RBACService) UpdateRole(role *Role) error {
	// This would typically be an admin operation
	// For now, we'll keep roles predefined
	return fmt.Errorf("role updates not yet implemented")
}

// DeleteRole deletes a role
func (s *RBACService) DeleteRole(roleID string) error {
	// This would typically be an admin operation
	// For now, we'll keep roles predefined
	return fmt.Errorf("role deletion not yet implemented")
}

// AssignDefaultRole assigns a default role to a new user
func (s *RBACService) AssignDefaultRole(userID string) error {
	// Default role for new users is "viewer"
	return s.AssignRole(userID, "viewer", "system")
}

// GetRoleByID gets a role by its ID
func (s *RBACService) GetRoleByID(roleID string) (*Role, error) {
	return s.store.GetRole(roleID)
}