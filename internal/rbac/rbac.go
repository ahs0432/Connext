package rbac

import (
	"errors"
	"sync"
	"time"

	"connext/internal/models"
)

var (
	ErrRoleNotFound      = errors.New("role not found")
	ErrPermissionDenied  = errors.New("permission denied")
	ErrRoleAlreadyExists = errors.New("role already exists")
)

// RBACService handles role-based access control
type RBACService struct {
	roles map[string]*models.Role
	mu    sync.RWMutex
}

// NewRBACService creates a new RBAC service
func NewRBACService() *RBACService {
	svc := &RBACService{
		roles: make(map[string]*models.Role),
	}

	// Create default roles
	svc.createDefaultRoles()

	return svc
}

// createDefaultRoles creates the default system roles
func (s *RBACService) createDefaultRoles() {
	// Admin role - full access
	s.CreateRole("admin", "Administrator", []models.Permission{
		{Resource: "*", Actions: []string{"*"}, Targets: []string{"*"}},
	})

	// Operator role - can manage SSH sessions and view audit logs
	s.CreateRole("operator", "Operator", []models.Permission{
		{Resource: "ssh", Actions: []string{"read", "write", "connect"}, Targets: []string{"*"}},
		{Resource: "sessions", Actions: []string{"read", "terminate"}, Targets: []string{"*"}},
		{Resource: "audit", Actions: []string{"read"}, Targets: []string{"*"}},
	})

	// User role - basic SSH access
	s.CreateRole("user", "User", []models.Permission{
		{Resource: "ssh", Actions: []string{"read", "connect"}, Targets: []string{"*"}},
		{Resource: "sessions", Actions: []string{"read"}, Targets: []string{"own"}},
	})

	// Auditor role - read-only access to audit logs
	s.CreateRole("auditor", "Auditor", []models.Permission{
		{Resource: "audit", Actions: []string{"read"}, Targets: []string{"*"}},
		{Resource: "sessions", Actions: []string{"read"}, Targets: []string{"*"}},
	})
}

// CreateRole creates a new role
func (s *RBACService) CreateRole(name, description string, permissions []models.Permission) (*models.Role, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.roles[name]; exists {
		return nil, ErrRoleAlreadyExists
	}

	role := &models.Role{
		ID:          name,
		Name:        name,
		Description: description,
		Permissions: permissions,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	s.roles[name] = role
	return role, nil
}

// GetRole returns a role by name
func (s *RBACService) GetRole(name string) (*models.Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	role, exists := s.roles[name]
	if !exists {
		return nil, ErrRoleNotFound
	}
	return role, nil
}

// ListRoles returns all roles
func (s *RBACService) ListRoles() []*models.Role {
	s.mu.RLock()
	defer s.mu.RUnlock()

	roles := make([]*models.Role, 0, len(s.roles))
	for _, role := range s.roles {
		roles = append(roles, role)
	}
	return roles
}

// UpdateRole updates an existing role
func (s *RBACService) UpdateRole(name string, permissions []models.Permission) (*models.Role, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	role, exists := s.roles[name]
	if !exists {
		return nil, ErrRoleNotFound
	}

	role.Permissions = permissions
	role.UpdatedAt = time.Now()
	return role, nil
}

// DeleteRole deletes a role
func (s *RBACService) DeleteRole(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.roles[name]; !exists {
		return ErrRoleNotFound
	}

	// Prevent deletion of system roles
	if name == "admin" || name == "user" {
		return errors.New("cannot delete system role")
	}

	delete(s.roles, name)
	return nil
}

// CheckPermission checks if a user with given roles has permission for an action
func (s *RBACService) CheckPermission(userRoles []string, resource, action, targetID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, roleName := range userRoles {
		role, exists := s.roles[roleName]
		if !exists {
			continue
		}

		for _, perm := range role.Permissions {
			if s.matchResource(perm.Resource, resource) &&
				s.matchAction(perm.Actions, action) &&
				s.matchTarget(perm.Targets, targetID) {
				return true
			}
		}
	}

	return false
}

// matchResource checks if the permission resource matches
func (s *RBACService) matchResource(permResource, resource string) bool {
	return permResource == "*" || permResource == resource
}

// matchAction checks if the permission actions contain the requested action
func (s *RBACService) matchAction(permActions []string, action string) bool {
	for _, a := range permActions {
		if a == "*" || a == action {
			return true
		}
	}
	return false
}

// matchTarget checks if the permission targets contain the requested target
func (s *RBACService) matchTarget(permTargets []string, targetID string) bool {
	for _, t := range permTargets {
		if t == "*" || t == targetID {
			return true
		}
	}
	return false
}

// GetUserPermissions returns all permissions for a user based on their roles
func (s *RBACService) GetUserPermissions(userRoles []string) []models.Permission {
	s.mu.RLock()
	defer s.mu.RUnlock()

	permMap := make(map[string]models.Permission)

	for _, roleName := range userRoles {
		role, exists := s.roles[roleName]
		if !exists {
			continue
		}

		for _, perm := range role.Permissions {
			key := perm.Resource + ":" + perm.Actions[0]
			permMap[key] = perm
		}
	}

	perms := make([]models.Permission, 0, len(permMap))
	for _, perm := range permMap {
		perms = append(perms, perm)
	}
	return perms
}
