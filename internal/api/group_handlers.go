package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"connext/internal/models"
	"connext/internal/storage"

	"github.com/gin-gonic/gin"
)

// GroupHandlers handles user group and server group operations
type GroupHandlers struct {
	userGroupRepo       *storage.UserGroupRepository
	serverGroupRepo     *storage.ServerGroupRepository
	serverAccessRepo    *storage.ServerAccessRepository
	credentialGroupRepo *storage.CredentialGroupRepository
	credentialAccessRepo *storage.CredentialAccessRepository
	userRepo            *storage.UserRepository
	serverRepo          *storage.SSHTargetRepository
}

// NewGroupHandlers creates new group handlers
func NewGroupHandlers(
	userGroupRepo *storage.UserGroupRepository,
	serverGroupRepo *storage.ServerGroupRepository,
	serverAccessRepo *storage.ServerAccessRepository,
	credentialGroupRepo *storage.CredentialGroupRepository,
	credentialAccessRepo *storage.CredentialAccessRepository,
	userRepo *storage.UserRepository,
	serverRepo *storage.SSHTargetRepository,
) *GroupHandlers {
	return &GroupHandlers{
		userGroupRepo:       userGroupRepo,
		serverGroupRepo:     serverGroupRepo,
		serverAccessRepo:    serverAccessRepo,
		credentialGroupRepo: credentialGroupRepo,
		credentialAccessRepo: credentialAccessRepo,
		userRepo:            userRepo,
		serverRepo:          serverRepo,
	}
}

// === User Groups ===

// CreateUserGroupRequest represents a request to create a user group
type CreateUserGroupRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Members     []string `json:"members"`
}

// HandleListUserGroups lists all user groups
func (h *GroupHandlers) HandleListUserGroups(c *gin.Context) {
	groups, err := h.userGroupRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// Enrich with member details
	type EnrichedUserGroup struct {
		*models.UserGroup
		MemberDetails []gin.H `json:"member_details"`
	}
	
	enrichedGroups := make([]EnrichedUserGroup, 0, len(groups))
	for _, group := range groups {
		details := make([]gin.H, 0)
		for _, memberID := range group.Members {
			user, err := h.userRepo.GetByID(memberID)
			if err == nil {
				details = append(details, gin.H{
					"id":       user.ID,
					"username": user.Username,
				})
			}
		}
		enrichedGroups = append(enrichedGroups, EnrichedUserGroup{
			UserGroup:     group,
			MemberDetails: details,
		})
	}
	
	c.JSON(http.StatusOK, gin.H{"groups": enrichedGroups})
}

// HandleCreateUserGroup creates a new user group
func (h *GroupHandlers) HandleCreateUserGroup(c *gin.Context) {
	var req CreateUserGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	if req.Members == nil {
		req.Members = []string{}
	}
	
	group := &models.UserGroup{
		ID:          generateGroupID(),
		Name:        req.Name,
		Description: req.Description,
		Members:     req.Members,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	if err := h.userGroupRepo.Create(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, group)
}

// HandleGetUserGroup retrieves a user group by ID
func (h *GroupHandlers) HandleGetUserGroup(c *gin.Context) {
	id := c.Param("id")
	group, err := h.userGroupRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	c.JSON(http.StatusOK, group)
}

// UpdateUserGroupRequest represents a request to update a user group
type UpdateUserGroupRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Members     []string `json:"members"`
}

// HandleUpdateUserGroup updates a user group
func (h *GroupHandlers) HandleUpdateUserGroup(c *gin.Context) {
	id := c.Param("id")
	
	group, err := h.userGroupRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	
	var req UpdateUserGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	if req.Name != "" {
		group.Name = req.Name
	}
	group.Description = req.Description
	if req.Members != nil {
		group.Members = req.Members
	}
	group.UpdatedAt = time.Now()
	
	if err := h.userGroupRepo.Update(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, group)
}

// HandleDeleteUserGroup deletes a user group
func (h *GroupHandlers) HandleDeleteUserGroup(c *gin.Context) {
	id := c.Param("id")
	if err := h.userGroupRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "group deleted"})
}

// === Server Groups ===

// CreateServerGroupRequest represents a request to create a server group
type CreateServerGroupRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Servers     []string `json:"servers"`
}

// HandleListServerGroups lists all server groups
func (h *GroupHandlers) HandleListServerGroups(c *gin.Context) {
	groups, err := h.serverGroupRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// Enrich with server details
	type EnrichedServerGroup struct {
		*models.ServerGroup
		ServerDetails []gin.H `json:"server_details"`
	}
	
	enrichedGroups := make([]EnrichedServerGroup, 0, len(groups))
	for _, group := range groups {
		details := make([]gin.H, 0)
		for _, serverID := range group.Servers {
			server, err := h.serverRepo.GetByID(serverID)
			if err == nil {
				details = append(details, gin.H{
					"id":       server.ID,
					"name":     server.Name,
					"hostname": server.Hostname,
				})
			}
		}
		enrichedGroups = append(enrichedGroups, EnrichedServerGroup{
			ServerGroup:   group,
			ServerDetails: details,
		})
	}
	
	c.JSON(http.StatusOK, gin.H{"groups": enrichedGroups})
}

// HandleCreateServerGroup creates a new server group
func (h *GroupHandlers) HandleCreateServerGroup(c *gin.Context) {
	var req CreateServerGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	if req.Servers == nil {
		req.Servers = []string{}
	}
	
	group := &models.ServerGroup{
		ID:          generateGroupID(),
		Name:        req.Name,
		Description: req.Description,
		Servers:     req.Servers,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	if err := h.serverGroupRepo.Create(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, group)
}

// HandleGetServerGroup retrieves a server group by ID
func (h *GroupHandlers) HandleGetServerGroup(c *gin.Context) {
	id := c.Param("id")
	group, err := h.serverGroupRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	c.JSON(http.StatusOK, group)
}

// UpdateServerGroupRequest represents a request to update a server group
type UpdateServerGroupRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Servers     []string `json:"servers"`
}

// HandleUpdateServerGroup updates a server group
func (h *GroupHandlers) HandleUpdateServerGroup(c *gin.Context) {
	id := c.Param("id")
	
	group, err := h.serverGroupRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	
	var req UpdateServerGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	if req.Name != "" {
		group.Name = req.Name
	}
	group.Description = req.Description
	if req.Servers != nil {
		group.Servers = req.Servers
	}
	group.UpdatedAt = time.Now()
	
	if err := h.serverGroupRepo.Update(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, group)
}

// HandleDeleteServerGroup deletes a server group
func (h *GroupHandlers) HandleDeleteServerGroup(c *gin.Context) {
	id := c.Param("id")
	if err := h.serverGroupRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "group deleted"})
}

// === Server Access ===

// CreateServerAccessRequest represents a request to create a server access rule
type CreateServerAccessRequest struct {
	Name           string   `json:"name" binding:"required"`
	Description    string   `json:"description"`
	UserIDs        []string `json:"user_ids"`
	UserGroupIDs   []string `json:"user_group_ids"`
	ServerIDs      []string `json:"server_ids"`
	ServerGroupIDs []string `json:"server_group_ids"`
	CanConnect     bool     `json:"can_connect"`
	CanUpload      bool     `json:"can_upload"`
	CanDownload    bool     `json:"can_download"`
	ValidFrom      string   `json:"valid_from"`
	ValidUntil     string   `json:"valid_until"`
	IsActive       bool     `json:"is_active"`
}

// HandleListServerAccess lists all server access rules
func (h *GroupHandlers) HandleListServerAccess(c *gin.Context) {
	accesses, err := h.serverAccessRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_rules": accesses})
}

// HandleCreateServerAccess creates a new server access rule
func (h *GroupHandlers) HandleCreateServerAccess(c *gin.Context) {
	var req CreateServerAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	// Initialize empty slices if nil
	if req.UserIDs == nil {
		req.UserIDs = []string{}
	}
	if req.UserGroupIDs == nil {
		req.UserGroupIDs = []string{}
	}
	if req.ServerIDs == nil {
		req.ServerIDs = []string{}
	}
	if req.ServerGroupIDs == nil {
		req.ServerGroupIDs = []string{}
	}
	
	access := &models.ServerAccess{
		ID:             generateGroupID(),
		Name:           req.Name,
		Description:    req.Description,
		UserIDs:        req.UserIDs,
		UserGroupIDs:   req.UserGroupIDs,
		ServerIDs:      req.ServerIDs,
		ServerGroupIDs: req.ServerGroupIDs,
		CanConnect:     req.CanConnect,
		CanUpload:      req.CanUpload,
		CanDownload:    req.CanDownload,
		IsActive:       req.IsActive,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	
	// Parse time fields
	if req.ValidFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidFrom); err == nil {
			access.ValidFrom = t
		}
	}
	if req.ValidUntil != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidUntil); err == nil {
			access.ValidUntil = t
		}
	}
	
	if err := h.serverAccessRepo.Create(access); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, access)
}

// HandleGetServerAccess retrieves a server access rule by ID
func (h *GroupHandlers) HandleGetServerAccess(c *gin.Context) {
	id := c.Param("id")
	access, err := h.serverAccessRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "access rule not found"})
		return
	}
	c.JSON(http.StatusOK, access)
}

// HandleUpdateServerAccess updates a server access rule
func (h *GroupHandlers) HandleUpdateServerAccess(c *gin.Context) {
	id := c.Param("id")
	
	access, err := h.serverAccessRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "access rule not found"})
		return
	}
	
	var req CreateServerAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	access.Name = req.Name
	access.Description = req.Description
	if req.UserIDs != nil {
		access.UserIDs = req.UserIDs
	}
	if req.UserGroupIDs != nil {
		access.UserGroupIDs = req.UserGroupIDs
	}
	if req.ServerIDs != nil {
		access.ServerIDs = req.ServerIDs
	}
	if req.ServerGroupIDs != nil {
		access.ServerGroupIDs = req.ServerGroupIDs
	}
	access.CanConnect = req.CanConnect
	access.CanUpload = req.CanUpload
	access.CanDownload = req.CanDownload
	access.IsActive = req.IsActive
	access.UpdatedAt = time.Now()
	
	// Parse time fields
	if req.ValidFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidFrom); err == nil {
			access.ValidFrom = t
		}
	} else {
		access.ValidFrom = time.Time{}
	}
	if req.ValidUntil != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidUntil); err == nil {
			access.ValidUntil = t
		}
	} else {
		access.ValidUntil = time.Time{}
	}
	
	if err := h.serverAccessRepo.Update(access); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, access)
}

// HandleDeleteServerAccess deletes a server access rule
func (h *GroupHandlers) HandleDeleteServerAccess(c *gin.Context) {
	id := c.Param("id")
	if err := h.serverAccessRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "access rule deleted"})
}

// HandleCheckAccess checks if a user has access to a server
func (h *GroupHandlers) HandleCheckAccess(c *gin.Context) {
	userID := c.Query("user_id")
	serverID := c.Query("server_id")
	
	if userID == "" || serverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and server_id are required"})
		return
	}
	
	hasAccess, permissions := h.CheckUserServerAccess(userID, serverID)
	
	c.JSON(http.StatusOK, gin.H{
		"has_access":  hasAccess,
		"permissions": permissions,
	})
}

// CheckUserServerAccess checks if a user has access to a server
func (h *GroupHandlers) CheckUserServerAccess(userID, serverID string) (bool, map[string]bool) {
	permissions := map[string]bool{
		"can_connect":  false,
		"can_upload":   false,
		"can_download": false,
	}
	
	// Get active access rules
	accessRules, err := h.serverAccessRepo.ListActive()
	if err != nil {
		return false, permissions
	}
	
	// Get user's groups
	userGroups, _ := h.userGroupRepo.GetGroupsByUserID(userID)
	userGroupIDs := make(map[string]bool)
	for _, g := range userGroups {
		userGroupIDs[g.ID] = true
	}
	
	// Get server's groups
	serverGroups, _ := h.serverGroupRepo.GetGroupsByServerID(serverID)
	serverGroupIDs := make(map[string]bool)
	for _, g := range serverGroups {
		serverGroupIDs[g.ID] = true
	}
	
	hasAccess := false
	
	for _, rule := range accessRules {
		// Check if user matches
		userMatch := false
		for _, uid := range rule.UserIDs {
			if uid == userID {
				userMatch = true
				break
			}
		}
		if !userMatch {
			for _, gid := range rule.UserGroupIDs {
				if userGroupIDs[gid] {
					userMatch = true
					break
				}
			}
		}
		
		if !userMatch {
			continue
		}
		
		// Check if server matches
		serverMatch := false
		for _, sid := range rule.ServerIDs {
			if sid == serverID {
				serverMatch = true
				break
			}
		}
		if !serverMatch {
			for _, gid := range rule.ServerGroupIDs {
				if serverGroupIDs[gid] {
					serverMatch = true
					break
				}
			}
		}
		
		if !serverMatch {
			continue
		}
		
		// User has access through this rule
		hasAccess = true
		if rule.CanConnect {
			permissions["can_connect"] = true
		}
		if rule.CanUpload {
			permissions["can_upload"] = true
		}
		if rule.CanDownload {
			permissions["can_download"] = true
		}
	}
	
	return hasAccess, permissions
}

// === Credential Groups ===

// CreateCredentialGroupRequest represents a request to create a credential group
type CreateCredentialGroupRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Credentials []string `json:"credentials"`
}

// HandleListCredentialGroups lists all credential groups
func (h *GroupHandlers) HandleListCredentialGroups(c *gin.Context) {
	groups, err := h.credentialGroupRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, groups)
}

// HandleCreateCredentialGroup creates a new credential group
func (h *GroupHandlers) HandleCreateCredentialGroup(c *gin.Context) {
	var req CreateCredentialGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	if req.Credentials == nil {
		req.Credentials = []string{}
	}
	
	group := &models.CredentialGroup{
		ID:          generateGroupID(),
		Name:        req.Name,
		Description: req.Description,
		Credentials: req.Credentials,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	if err := h.credentialGroupRepo.Create(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, group)
}

// HandleUpdateCredentialGroup updates a credential group
func (h *GroupHandlers) HandleUpdateCredentialGroup(c *gin.Context) {
	id := c.Param("id")
	
	group, err := h.credentialGroupRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential group not found"})
		return
	}
	
	var req CreateCredentialGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	group.Name = req.Name
	group.Description = req.Description
	if req.Credentials != nil {
		group.Credentials = req.Credentials
	}
	group.UpdatedAt = time.Now()
	
	if err := h.credentialGroupRepo.Update(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, group)
}

// HandleDeleteCredentialGroup deletes a credential group
func (h *GroupHandlers) HandleDeleteCredentialGroup(c *gin.Context) {
	id := c.Param("id")
	
	if err := h.credentialGroupRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "credential group deleted"})
}

// === Credential Access ===

// CreateCredentialAccessRequest represents a request to create credential access
type CreateCredentialAccessRequest struct {
	Name               string   `json:"name" binding:"required"`
	Description        string   `json:"description"`
	UserIDs            []string `json:"user_ids"`
	UserGroupIDs       []string `json:"user_group_ids"`
	CredentialIDs      []string `json:"credential_ids"`
	GlobalCredentialIDs []string `json:"global_credential_ids"`
	CredentialGroupIDs []string `json:"credential_group_ids"`
	CanUse             bool     `json:"can_use"`
	CanView            bool     `json:"can_view"`
	CanManage          bool     `json:"can_manage"`
	ValidFrom          string   `json:"valid_from"`
	ValidUntil         string   `json:"valid_until"`
	IsActive           bool     `json:"is_active"`
}

// HandleListCredentialAccess lists all credential access rules
func (h *GroupHandlers) HandleListCredentialAccess(c *gin.Context) {
	accessList, err := h.credentialAccessRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, accessList)
}

// HandleCreateCredentialAccess creates a new credential access rule
func (h *GroupHandlers) HandleCreateCredentialAccess(c *gin.Context) {
	var req CreateCredentialAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	access := &models.CredentialAccess{
		ID:                 generateGroupID(),
		Name:               req.Name,
		Description:        req.Description,
		UserIDs:            defaultStringSlice(req.UserIDs),
		UserGroupIDs:       defaultStringSlice(req.UserGroupIDs),
		CredentialIDs:      defaultStringSlice(req.CredentialIDs),
		GlobalCredentialIDs: defaultStringSlice(req.GlobalCredentialIDs),
		CredentialGroupIDs: defaultStringSlice(req.CredentialGroupIDs),
		CanUse:             req.CanUse,
		CanView:            req.CanView,
		CanManage:          req.CanManage,
		IsActive:           req.IsActive,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	
	if req.ValidFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidFrom); err == nil {
			access.ValidFrom = t
		}
	}
	if req.ValidUntil != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidUntil); err == nil {
			access.ValidUntil = t
		}
	}
	
	if err := h.credentialAccessRepo.Create(access); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, access)
}

// HandleUpdateCredentialAccess updates a credential access rule
func (h *GroupHandlers) HandleUpdateCredentialAccess(c *gin.Context) {
	id := c.Param("id")
	
	access, err := h.credentialAccessRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential access not found"})
		return
	}
	
	var req CreateCredentialAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	access.Name = req.Name
	access.Description = req.Description
	access.UserIDs = defaultStringSlice(req.UserIDs)
	access.UserGroupIDs = defaultStringSlice(req.UserGroupIDs)
	access.CredentialIDs = defaultStringSlice(req.CredentialIDs)
	access.GlobalCredentialIDs = defaultStringSlice(req.GlobalCredentialIDs)
	access.CredentialGroupIDs = defaultStringSlice(req.CredentialGroupIDs)
	access.CanUse = req.CanUse
	access.CanView = req.CanView
	access.CanManage = req.CanManage
	access.IsActive = req.IsActive
	access.UpdatedAt = time.Now()
	
	if req.ValidFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidFrom); err == nil {
			access.ValidFrom = t
		}
	} else {
		access.ValidFrom = time.Time{}
	}
	if req.ValidUntil != "" {
		if t, err := time.Parse(time.RFC3339, req.ValidUntil); err == nil {
			access.ValidUntil = t
		}
	} else {
		access.ValidUntil = time.Time{}
	}
	
	if err := h.credentialAccessRepo.Update(access); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, access)
}

// HandleDeleteCredentialAccess deletes a credential access rule
func (h *GroupHandlers) HandleDeleteCredentialAccess(c *gin.Context) {
	id := c.Param("id")
	
	if err := h.credentialAccessRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "credential access deleted"})
}

// CheckUserCredentialAccess checks if a user has access to a specific credential
func (h *GroupHandlers) CheckUserCredentialAccess(userID, credentialID string, isGlobal bool) (bool, map[string]bool) {
	// Get user's groups
	userGroups, err := h.userGroupRepo.GetGroupsByUserID(userID)
	if err != nil {
		return false, map[string]bool{}
	}
	
	userGroupIDs := make([]string, len(userGroups))
	for i, g := range userGroups {
		userGroupIDs[i] = g.ID
	}
	
	return h.credentialAccessRepo.CheckCredentialAccess(userID, credentialID, isGlobal, userGroupIDs)
}

func generateGroupID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func defaultStringSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
