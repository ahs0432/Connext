package api

import (
	"net/http"

	"connext/internal/models"

	"github.com/gin-gonic/gin"
)

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// handleLogin handles user login
func (s *Server) handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	user, token, err := s.authService.Authenticate(req.Username, req.Password)
	if err != nil {
		// Log failed login
		s.auditService.LogLogin("", req.Username, c.ClientIP(), false)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// Log successful login
	s.auditService.LogLogin(user.ID, user.Username, c.ClientIP(), true)

	// Set cookie
	c.SetCookie("token", token, 86400, "/", "", false, true)

	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  user,
	})
}

// handleLogout handles user logout
func (s *Server) handleLogout(c *gin.Context) {
	userID, _ := c.Get("userID")
	username, _ := c.Get("username")

	// Log logout
	s.auditService.LogLogout(userID.(string), username.(string), c.ClientIP())

	// Clear cookie
	c.SetCookie("token", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
}

// handleMe returns the current user info
func (s *Server) handleMe(c *gin.Context) {
	userID, _ := c.Get("userID")

	user, err := s.authService.GetUserByID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// handleListUsers returns all users
func (s *Server) handleListUsers(c *gin.Context) {
	users := s.authService.ListUsers()
	c.JSON(http.StatusOK, users)
}

// CreateUserRequest represents a create user request
type CreateUserRequest struct {
	Username    string   `json:"username" binding:"required"`
	Email       string   `json:"email" binding:"required"`
	Password    string   `json:"password" binding:"required"`
	DisplayName string   `json:"display_name"`
	Roles       []string `json:"roles"`
}

// handleCreateUser creates a new user
func (s *Server) handleCreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if len(req.Roles) == 0 {
		req.Roles = []string{"user"}
	}

	user, err := s.authService.CreateUser(req.Username, req.Email, req.Password, req.DisplayName, req.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// handleListRoles returns all roles
func (s *Server) handleListRoles(c *gin.Context) {
	roles := s.rbacService.ListRoles()
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

// handleGetUser returns a specific user
func (s *Server) handleGetUser(c *gin.Context) {
	id := c.Param("id")
	user, err := s.authService.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	IsActive    *bool  `json:"is_active"`
}

// handleUpdateUser updates a user
func (s *Server) handleUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	user, err := s.authService.UpdateUser(id, req.Email, req.DisplayName, req.IsActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// handleDeleteUser deletes a user
func (s *Server) handleDeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := s.authService.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}

// UpdateUserRolesRequest represents an update user roles request
type UpdateUserRolesRequest struct {
	Roles []string `json:"roles" binding:"required"`
}

// handleUpdateUserRoles updates a user's roles
func (s *Server) handleUpdateUserRoles(c *gin.Context) {
	id := c.Param("id")
	var req UpdateUserRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	user, err := s.authService.UpdateUserRoles(id, req.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// CreateRoleRequest represents a create role request
type CreateRoleRequest struct {
	Name        string              `json:"name" binding:"required"`
	Description string              `json:"description"`
	Permissions []models.Permission `json:"permissions"`
}

// handleCreateRole creates a new role
func (s *Server) handleCreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	role, err := s.rbacService.CreateRole(req.Name, req.Description, req.Permissions)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, role)
}

// handleGetRole returns a specific role
func (s *Server) handleGetRole(c *gin.Context) {
	id := c.Param("id")
	role, err := s.rbacService.GetRole(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}
	c.JSON(http.StatusOK, role)
}

// UpdateRoleRequest represents an update role request
type UpdateRoleRequest struct {
	Description string              `json:"description"`
	Permissions []models.Permission `json:"permissions" binding:"required"`
}

// handleUpdateRole updates a role
func (s *Server) handleUpdateRole(c *gin.Context) {
	id := c.Param("id")
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	role, err := s.rbacService.UpdateRole(id, req.Permissions)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, role)
}

// handleDeleteRole deletes a role
func (s *Server) handleDeleteRole(c *gin.Context) {
	id := c.Param("id")
	if err := s.rbacService.DeleteRole(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "role deleted"})
}

// ChangePasswordRequest represents a change password request
type ChangePasswordRequest struct {
	Password string `json:"password" binding:"required,min=6"`
}

// handleChangePassword changes a user's password
func (s *Server) handleChangePassword(c *gin.Context) {
	id := c.Param("id")
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if err := s.authService.ChangePassword(id, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed"})
}
