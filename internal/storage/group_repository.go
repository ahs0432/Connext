package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"connext/internal/models"
)

// UserGroupRepository handles user group database operations
type UserGroupRepository struct {
	db *sql.DB
}

// NewUserGroupRepository creates a new user group repository
func NewUserGroupRepository(db *Database) *UserGroupRepository {
	return &UserGroupRepository{db: db.GetDB()}
}

// Create creates a new user group
func (r *UserGroupRepository) Create(group *models.UserGroup) error {
	membersJSON, _ := json.Marshal(group.Members)
	
	_, err := r.db.Exec(`
		INSERT INTO user_groups (id, name, description, members, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, group.ID, group.Name, group.Description, string(membersJSON),
		timeToString(group.CreatedAt), timeToString(group.UpdatedAt))
	
	if err != nil {
		return err
	}
	return nil
}

// GetByID retrieves a user group by ID
func (r *UserGroupRepository) GetByID(id string) (*models.UserGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, members, created_at, updated_at
		FROM user_groups WHERE id = ?
	`, id)
	
	return r.scanUserGroup(row)
}

// GetByName retrieves a user group by name
func (r *UserGroupRepository) GetByName(name string) (*models.UserGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, members, created_at, updated_at
		FROM user_groups WHERE name = ?
	`, name)
	
	return r.scanUserGroup(row)
}

// List returns all user groups
func (r *UserGroupRepository) List() ([]*models.UserGroup, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description, members, created_at, updated_at
		FROM user_groups ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var groups []*models.UserGroup
	for rows.Next() {
		group, err := r.scanUserGroupRow(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	
	return groups, nil
}

// Update updates a user group
func (r *UserGroupRepository) Update(group *models.UserGroup) error {
	membersJSON, _ := json.Marshal(group.Members)
	
	_, err := r.db.Exec(`
		UPDATE user_groups
		SET name = ?, description = ?, members = ?, updated_at = ?
		WHERE id = ?
	`, group.Name, group.Description, string(membersJSON),
		timeToString(group.UpdatedAt), group.ID)
	
	return err
}

// Delete deletes a user group
func (r *UserGroupRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM user_groups WHERE id = ?`, id)
	return err
}

// GetGroupsByUserID returns all groups that contain the given user
func (r *UserGroupRepository) GetGroupsByUserID(userID string) ([]*models.UserGroup, error) {
	groups, err := r.List()
	if err != nil {
		return nil, err
	}
	
	var result []*models.UserGroup
	for _, group := range groups {
		for _, memberID := range group.Members {
			if memberID == userID {
				result = append(result, group)
				break
			}
		}
	}
	
	return result, nil
}

func (r *UserGroupRepository) scanUserGroup(row *sql.Row) (*models.UserGroup, error) {
	var group models.UserGroup
	var membersJSON string
	var createdAt, updatedAt string
	
	err := row.Scan(&group.ID, &group.Name, &group.Description, &membersJSON, &createdAt, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	
	json.Unmarshal([]byte(membersJSON), &group.Members)
	if group.Members == nil {
		group.Members = []string{}
	}
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	
	return &group, nil
}

func (r *UserGroupRepository) scanUserGroupRow(rows *sql.Rows) (*models.UserGroup, error) {
	var group models.UserGroup
	var membersJSON string
	var createdAt, updatedAt string
	
	err := rows.Scan(&group.ID, &group.Name, &group.Description, &membersJSON, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(membersJSON), &group.Members)
	if group.Members == nil {
		group.Members = []string{}
	}
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	
	return &group, nil
}

// ServerGroupRepository handles server group database operations
type ServerGroupRepository struct {
	db *sql.DB
}

// NewServerGroupRepository creates a new server group repository
func NewServerGroupRepository(db *Database) *ServerGroupRepository {
	return &ServerGroupRepository{db: db.GetDB()}
}

// Create creates a new server group
func (r *ServerGroupRepository) Create(group *models.ServerGroup) error {
	serversJSON, _ := json.Marshal(group.Servers)
	
	_, err := r.db.Exec(`
		INSERT INTO server_groups (id, name, description, servers, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, group.ID, group.Name, group.Description, string(serversJSON),
		timeToString(group.CreatedAt), timeToString(group.UpdatedAt))
	
	return err
}

// GetByID retrieves a server group by ID
func (r *ServerGroupRepository) GetByID(id string) (*models.ServerGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, servers, created_at, updated_at
		FROM server_groups WHERE id = ?
	`, id)
	
	return r.scanServerGroup(row)
}

// GetByName retrieves a server group by name
func (r *ServerGroupRepository) GetByName(name string) (*models.ServerGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, servers, created_at, updated_at
		FROM server_groups WHERE name = ?
	`, name)
	
	return r.scanServerGroup(row)
}

// List returns all server groups
func (r *ServerGroupRepository) List() ([]*models.ServerGroup, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description, servers, created_at, updated_at
		FROM server_groups ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var groups []*models.ServerGroup
	for rows.Next() {
		group, err := r.scanServerGroupRow(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	
	return groups, nil
}

// Update updates a server group
func (r *ServerGroupRepository) Update(group *models.ServerGroup) error {
	serversJSON, _ := json.Marshal(group.Servers)
	
	_, err := r.db.Exec(`
		UPDATE server_groups
		SET name = ?, description = ?, servers = ?, updated_at = ?
		WHERE id = ?
	`, group.Name, group.Description, string(serversJSON),
		timeToString(group.UpdatedAt), group.ID)
	
	return err
}

// Delete deletes a server group
func (r *ServerGroupRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM server_groups WHERE id = ?`, id)
	return err
}

// GetGroupsByServerID returns all groups that contain the given server
func (r *ServerGroupRepository) GetGroupsByServerID(serverID string) ([]*models.ServerGroup, error) {
	groups, err := r.List()
	if err != nil {
		return nil, err
	}
	
	var result []*models.ServerGroup
	for _, group := range groups {
		for _, srvID := range group.Servers {
			if srvID == serverID {
				result = append(result, group)
				break
			}
		}
	}
	
	return result, nil
}

func (r *ServerGroupRepository) scanServerGroup(row *sql.Row) (*models.ServerGroup, error) {
	var group models.ServerGroup
	var serversJSON string
	var createdAt, updatedAt string
	
	err := row.Scan(&group.ID, &group.Name, &group.Description, &serversJSON, &createdAt, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	
	json.Unmarshal([]byte(serversJSON), &group.Servers)
	if group.Servers == nil {
		group.Servers = []string{}
	}
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	
	return &group, nil
}

func (r *ServerGroupRepository) scanServerGroupRow(rows *sql.Rows) (*models.ServerGroup, error) {
	var group models.ServerGroup
	var serversJSON string
	var createdAt, updatedAt string
	
	err := rows.Scan(&group.ID, &group.Name, &group.Description, &serversJSON, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(serversJSON), &group.Servers)
	if group.Servers == nil {
		group.Servers = []string{}
	}
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	
	return &group, nil
}

// ServerAccessRepository handles server access database operations
type ServerAccessRepository struct {
	db *sql.DB
}

// NewServerAccessRepository creates a new server access repository
func NewServerAccessRepository(db *Database) *ServerAccessRepository {
	return &ServerAccessRepository{db: db.GetDB()}
}

// Create creates a new server access rule
func (r *ServerAccessRepository) Create(access *models.ServerAccess) error {
	userIDsJSON, _ := json.Marshal(access.UserIDs)
	userGroupIDsJSON, _ := json.Marshal(access.UserGroupIDs)
	serverIDsJSON, _ := json.Marshal(access.ServerIDs)
	serverGroupIDsJSON, _ := json.Marshal(access.ServerGroupIDs)
	
	_, err := r.db.Exec(`
		INSERT INTO server_access (
			id, name, description, user_ids, user_group_ids, server_ids, server_group_ids,
			can_connect, can_upload, can_download, valid_from, valid_until, is_active,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, access.ID, access.Name, access.Description,
		string(userIDsJSON), string(userGroupIDsJSON),
		string(serverIDsJSON), string(serverGroupIDsJSON),
		access.CanConnect, access.CanUpload, access.CanDownload,
		nullTime(access.ValidFrom), nullTime(access.ValidUntil), access.IsActive,
		timeToString(access.CreatedAt), timeToString(access.UpdatedAt))
	
	return err
}

// GetByID retrieves a server access rule by ID
func (r *ServerAccessRepository) GetByID(id string) (*models.ServerAccess, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, user_ids, user_group_ids, server_ids, server_group_ids,
			can_connect, can_upload, can_download, valid_from, valid_until, is_active,
			created_at, updated_at
		FROM server_access WHERE id = ?
	`, id)
	
	return r.scanServerAccess(row)
}

// List returns all server access rules
func (r *ServerAccessRepository) List() ([]*models.ServerAccess, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description, user_ids, user_group_ids, server_ids, server_group_ids,
			can_connect, can_upload, can_download, valid_from, valid_until, is_active,
			created_at, updated_at
		FROM server_access ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var accesses []*models.ServerAccess
	for rows.Next() {
		access, err := r.scanServerAccessRow(rows)
		if err != nil {
			return nil, err
		}
		accesses = append(accesses, access)
	}
	
	return accesses, nil
}

// ListActive returns all active server access rules
func (r *ServerAccessRepository) ListActive() ([]*models.ServerAccess, error) {
	now := time.Now()
	rows, err := r.db.Query(`
		SELECT id, name, description, user_ids, user_group_ids, server_ids, server_group_ids,
			can_connect, can_upload, can_download, valid_from, valid_until, is_active,
			created_at, updated_at
		FROM server_access 
		WHERE is_active = 1 
		AND (valid_from IS NULL OR valid_from <= ?)
		AND (valid_until IS NULL OR valid_until >= ?)
		ORDER BY name
	`, now, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var accesses []*models.ServerAccess
	for rows.Next() {
		access, err := r.scanServerAccessRow(rows)
		if err != nil {
			return nil, err
		}
		accesses = append(accesses, access)
	}
	
	return accesses, nil
}

// Update updates a server access rule
func (r *ServerAccessRepository) Update(access *models.ServerAccess) error {
	userIDsJSON, _ := json.Marshal(access.UserIDs)
	userGroupIDsJSON, _ := json.Marshal(access.UserGroupIDs)
	serverIDsJSON, _ := json.Marshal(access.ServerIDs)
	serverGroupIDsJSON, _ := json.Marshal(access.ServerGroupIDs)
	
	_, err := r.db.Exec(`
		UPDATE server_access SET
			name = ?, description = ?, user_ids = ?, user_group_ids = ?,
			server_ids = ?, server_group_ids = ?, can_connect = ?, can_upload = ?,
			can_download = ?, valid_from = ?, valid_until = ?, is_active = ?, updated_at = ?
		WHERE id = ?
	`, access.Name, access.Description,
		string(userIDsJSON), string(userGroupIDsJSON),
		string(serverIDsJSON), string(serverGroupIDsJSON),
		access.CanConnect, access.CanUpload, access.CanDownload,
		nullTime(access.ValidFrom), nullTime(access.ValidUntil), access.IsActive,
		timeToString(access.UpdatedAt), access.ID)
	
	return err
}

// Delete deletes a server access rule
func (r *ServerAccessRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM server_access WHERE id = ?`, id)
	return err
}

func (r *ServerAccessRepository) scanServerAccess(row *sql.Row) (*models.ServerAccess, error) {
	var access models.ServerAccess
	var userIDsJSON, userGroupIDsJSON, serverIDsJSON, serverGroupIDsJSON string
	var validFrom, validUntil sql.NullTime
	var createdAt, updatedAt string
	
	err := row.Scan(
		&access.ID, &access.Name, &access.Description,
		&userIDsJSON, &userGroupIDsJSON, &serverIDsJSON, &serverGroupIDsJSON,
		&access.CanConnect, &access.CanUpload, &access.CanDownload,
		&validFrom, &validUntil, &access.IsActive,
		&createdAt, &updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	
	json.Unmarshal([]byte(userIDsJSON), &access.UserIDs)
	json.Unmarshal([]byte(userGroupIDsJSON), &access.UserGroupIDs)
	json.Unmarshal([]byte(serverIDsJSON), &access.ServerIDs)
	json.Unmarshal([]byte(serverGroupIDsJSON), &access.ServerGroupIDs)
	
	if access.UserIDs == nil {
		access.UserIDs = []string{}
	}
	if access.UserGroupIDs == nil {
		access.UserGroupIDs = []string{}
	}
	if access.ServerIDs == nil {
		access.ServerIDs = []string{}
	}
	if access.ServerGroupIDs == nil {
		access.ServerGroupIDs = []string{}
	}
	
	access.ValidFrom = getTime(validFrom)
	access.ValidUntil = getTime(validUntil)
	access.CreatedAt = parseTime(createdAt)
	access.UpdatedAt = parseTime(updatedAt)
	
	return &access, nil
}

func (r *ServerAccessRepository) scanServerAccessRow(rows *sql.Rows) (*models.ServerAccess, error) {
	var access models.ServerAccess
	var userIDsJSON, userGroupIDsJSON, serverIDsJSON, serverGroupIDsJSON string
	var validFrom, validUntil sql.NullTime
	var createdAt, updatedAt string
	
	err := rows.Scan(
		&access.ID, &access.Name, &access.Description,
		&userIDsJSON, &userGroupIDsJSON, &serverIDsJSON, &serverGroupIDsJSON,
		&access.CanConnect, &access.CanUpload, &access.CanDownload,
		&validFrom, &validUntil, &access.IsActive,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(userIDsJSON), &access.UserIDs)
	json.Unmarshal([]byte(userGroupIDsJSON), &access.UserGroupIDs)
	json.Unmarshal([]byte(serverIDsJSON), &access.ServerIDs)
	json.Unmarshal([]byte(serverGroupIDsJSON), &access.ServerGroupIDs)
	
	if access.UserIDs == nil {
		access.UserIDs = []string{}
	}
	if access.UserGroupIDs == nil {
		access.UserGroupIDs = []string{}
	}
	if access.ServerIDs == nil {
		access.ServerIDs = []string{}
	}
	if access.ServerGroupIDs == nil {
		access.ServerGroupIDs = []string{}
	}
	
	access.ValidFrom = getTime(validFrom)
	access.ValidUntil = getTime(validUntil)
	access.CreatedAt = parseTime(createdAt)
	access.UpdatedAt = parseTime(updatedAt)
	
	return &access, nil
}

// CredentialGroupRepository handles credential group database operations
type CredentialGroupRepository struct {
	db *sql.DB
}

// NewCredentialGroupRepository creates a new credential group repository
func NewCredentialGroupRepository(db *Database) *CredentialGroupRepository {
	return &CredentialGroupRepository{db: db.GetDB()}
}

// Create creates a new credential group
func (r *CredentialGroupRepository) Create(group *models.CredentialGroup) error {
	credentialsJSON, _ := json.Marshal(group.Credentials)
	
	_, err := r.db.Exec(`
		INSERT INTO credential_groups (id, name, description, credentials, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, group.ID, group.Name, group.Description, string(credentialsJSON),
		timeToString(group.CreatedAt), timeToString(group.UpdatedAt))
	
	return err
}

// GetByID retrieves a credential group by ID
func (r *CredentialGroupRepository) GetByID(id string) (*models.CredentialGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, credentials, created_at, updated_at
		FROM credential_groups WHERE id = ?
	`, id)
	
	return r.scanCredentialGroup(row)
}

// List returns all credential groups
func (r *CredentialGroupRepository) List() ([]*models.CredentialGroup, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description, credentials, created_at, updated_at
		FROM credential_groups ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var groups []*models.CredentialGroup
	for rows.Next() {
		group, err := r.scanCredentialGroupRow(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	
	return groups, nil
}

// Update updates a credential group
func (r *CredentialGroupRepository) Update(group *models.CredentialGroup) error {
	credentialsJSON, _ := json.Marshal(group.Credentials)
	
	_, err := r.db.Exec(`
		UPDATE credential_groups
		SET name = ?, description = ?, credentials = ?, updated_at = ?
		WHERE id = ?
	`, group.Name, group.Description, string(credentialsJSON),
		timeToString(group.UpdatedAt), group.ID)
	
	return err
}

// Delete deletes a credential group
func (r *CredentialGroupRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM credential_groups WHERE id = ?`, id)
	return err
}

func (r *CredentialGroupRepository) scanCredentialGroup(row *sql.Row) (*models.CredentialGroup, error) {
	var group models.CredentialGroup
	var credentialsJSON string
	var createdAt, updatedAt string
	
	err := row.Scan(&group.ID, &group.Name, &group.Description, &credentialsJSON, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(credentialsJSON), &group.Credentials)
	if group.Credentials == nil {
		group.Credentials = []string{}
	}
	
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	
	return &group, nil
}

func (r *CredentialGroupRepository) scanCredentialGroupRow(rows *sql.Rows) (*models.CredentialGroup, error) {
	var group models.CredentialGroup
	var credentialsJSON string
	var createdAt, updatedAt string
	
	err := rows.Scan(&group.ID, &group.Name, &group.Description, &credentialsJSON, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(credentialsJSON), &group.Credentials)
	if group.Credentials == nil {
		group.Credentials = []string{}
	}
	
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	
	return &group, nil
}

// CredentialAccessRepository handles credential access database operations
type CredentialAccessRepository struct {
	db              *sql.DB
	credGroupRepo   *CredentialGroupRepository
}

// NewCredentialAccessRepository creates a new credential access repository
func NewCredentialAccessRepository(db *Database, credGroupRepo *CredentialGroupRepository) *CredentialAccessRepository {
	return &CredentialAccessRepository{db: db.GetDB(), credGroupRepo: credGroupRepo}
}

// Create creates a new credential access rule
func (r *CredentialAccessRepository) Create(access *models.CredentialAccess) error {
	userIDsJSON, _ := json.Marshal(access.UserIDs)
	userGroupIDsJSON, _ := json.Marshal(access.UserGroupIDs)
	credentialIDsJSON, _ := json.Marshal(access.CredentialIDs)
	globalCredentialIDsJSON, _ := json.Marshal(access.GlobalCredentialIDs)
	credentialGroupIDsJSON, _ := json.Marshal(access.CredentialGroupIDs)
	
	_, err := r.db.Exec(`
		INSERT INTO credential_access (
			id, name, description,
			user_ids, user_group_ids,
			credential_ids, global_credential_ids, credential_group_ids,
			can_use, can_view, can_manage,
			valid_from, valid_until, is_active,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, access.ID, access.Name, access.Description,
		string(userIDsJSON), string(userGroupIDsJSON),
		string(credentialIDsJSON), string(globalCredentialIDsJSON), string(credentialGroupIDsJSON),
		access.CanUse, access.CanView, access.CanManage,
		nullTime(access.ValidFrom), nullTime(access.ValidUntil), access.IsActive,
		timeToString(access.CreatedAt), timeToString(access.UpdatedAt))
	
	return err
}

// GetByID retrieves a credential access rule by ID
func (r *CredentialAccessRepository) GetByID(id string) (*models.CredentialAccess, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description,
			user_ids, user_group_ids,
			credential_ids, global_credential_ids, credential_group_ids,
			can_use, can_view, can_manage,
			valid_from, valid_until, is_active,
			created_at, updated_at
		FROM credential_access WHERE id = ?
	`, id)
	
	return r.scanCredentialAccess(row)
}

// List returns all credential access rules
func (r *CredentialAccessRepository) List() ([]*models.CredentialAccess, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description,
			user_ids, user_group_ids,
			credential_ids, global_credential_ids, credential_group_ids,
			can_use, can_view, can_manage,
			valid_from, valid_until, is_active,
			created_at, updated_at
		FROM credential_access ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var accessList []*models.CredentialAccess
	for rows.Next() {
		access, err := r.scanCredentialAccessRow(rows)
		if err != nil {
			return nil, err
		}
		accessList = append(accessList, access)
	}
	
	return accessList, nil
}

// Update updates a credential access rule
func (r *CredentialAccessRepository) Update(access *models.CredentialAccess) error {
	userIDsJSON, _ := json.Marshal(access.UserIDs)
	userGroupIDsJSON, _ := json.Marshal(access.UserGroupIDs)
	credentialIDsJSON, _ := json.Marshal(access.CredentialIDs)
	globalCredentialIDsJSON, _ := json.Marshal(access.GlobalCredentialIDs)
	credentialGroupIDsJSON, _ := json.Marshal(access.CredentialGroupIDs)
	
	_, err := r.db.Exec(`
		UPDATE credential_access SET
			name = ?, description = ?,
			user_ids = ?, user_group_ids = ?,
			credential_ids = ?, global_credential_ids = ?, credential_group_ids = ?,
			can_use = ?, can_view = ?, can_manage = ?,
			valid_from = ?, valid_until = ?, is_active = ?,
			updated_at = ?
		WHERE id = ?
	`, access.Name, access.Description,
		string(userIDsJSON), string(userGroupIDsJSON),
		string(credentialIDsJSON), string(globalCredentialIDsJSON), string(credentialGroupIDsJSON),
		access.CanUse, access.CanView, access.CanManage,
		nullTime(access.ValidFrom), nullTime(access.ValidUntil), access.IsActive,
		timeToString(access.UpdatedAt), access.ID)
	
	return err
}

// Delete deletes a credential access rule
func (r *CredentialAccessRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM credential_access WHERE id = ?`, id)
	return err
}

// CheckCredentialAccess checks if a user has access to a specific credential
func (r *CredentialAccessRepository) CheckCredentialAccess(userID, credentialID string, isGlobal bool, userGroupIDs []string) (bool, map[string]bool) {
	permissions := map[string]bool{
		"can_use":    false,
		"can_view":   false,
		"can_manage": false,
	}
	
	accessList, err := r.List()
	if err != nil {
		return false, permissions
	}
	
	now := time.Now()
	
	for _, access := range accessList {
		if !access.IsActive {
			continue
		}
		
		// Check time-based access
		if !access.ValidFrom.IsZero() && now.Before(access.ValidFrom) {
			continue
		}
		if !access.ValidUntil.IsZero() && now.After(access.ValidUntil) {
			continue
		}
		
		// Check if user matches
		userMatches := false
		for _, uid := range access.UserIDs {
			if uid == userID {
				userMatches = true
				break
			}
		}
		if !userMatches {
			for _, ugid := range access.UserGroupIDs {
				for _, userUgid := range userGroupIDs {
					if ugid == userUgid {
						userMatches = true
						break
					}
				}
				if userMatches {
					break
				}
			}
		}
		
		if !userMatches {
			continue
		}
		
		// Check if credential matches
		credentialMatches := false
		if isGlobal {
			for _, gcid := range access.GlobalCredentialIDs {
				if gcid == credentialID {
					credentialMatches = true
					break
				}
			}
		} else {
			for _, cid := range access.CredentialIDs {
				if cid == credentialID {
					credentialMatches = true
					break
				}
			}
		}
		
		// Check credential groups
		if !credentialMatches && r.credGroupRepo != nil {
			for _, cgid := range access.CredentialGroupIDs {
				if cgid != "" {
					group, err := r.credGroupRepo.GetByID(cgid)
					if err == nil && group != nil {
						for _, credID := range group.Credentials {
							if credID == credentialID {
								credentialMatches = true
								break
							}
						}
					}
				}
				if credentialMatches {
					break
				}
			}
		}
		
		if credentialMatches {
			if access.CanUse {
				permissions["can_use"] = true
			}
			if access.CanView {
				permissions["can_view"] = true
			}
			if access.CanManage {
				permissions["can_manage"] = true
			}
		}
	}
	
	hasAccess := permissions["can_use"] || permissions["can_view"] || permissions["can_manage"]
	return hasAccess, permissions
}

func (r *CredentialAccessRepository) scanCredentialAccess(row *sql.Row) (*models.CredentialAccess, error) {
	var access models.CredentialAccess
	var userIDsJSON, userGroupIDsJSON, credentialIDsJSON, globalCredentialIDsJSON, credentialGroupIDsJSON string
	var validFrom, validUntil sql.NullTime
	var createdAt, updatedAt string
	
	err := row.Scan(
		&access.ID, &access.Name, &access.Description,
		&userIDsJSON, &userGroupIDsJSON,
		&credentialIDsJSON, &globalCredentialIDsJSON, &credentialGroupIDsJSON,
		&access.CanUse, &access.CanView, &access.CanManage,
		&validFrom, &validUntil, &access.IsActive,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(userIDsJSON), &access.UserIDs)
	json.Unmarshal([]byte(userGroupIDsJSON), &access.UserGroupIDs)
	json.Unmarshal([]byte(credentialIDsJSON), &access.CredentialIDs)
	json.Unmarshal([]byte(globalCredentialIDsJSON), &access.GlobalCredentialIDs)
	json.Unmarshal([]byte(credentialGroupIDsJSON), &access.CredentialGroupIDs)
	
	if access.UserIDs == nil {
		access.UserIDs = []string{}
	}
	if access.UserGroupIDs == nil {
		access.UserGroupIDs = []string{}
	}
	if access.CredentialIDs == nil {
		access.CredentialIDs = []string{}
	}
	if access.GlobalCredentialIDs == nil {
		access.GlobalCredentialIDs = []string{}
	}
	if access.CredentialGroupIDs == nil {
		access.CredentialGroupIDs = []string{}
	}
	
	access.ValidFrom = getTime(validFrom)
	access.ValidUntil = getTime(validUntil)
	access.CreatedAt = parseTime(createdAt)
	access.UpdatedAt = parseTime(updatedAt)
	
	return &access, nil
}

func (r *CredentialAccessRepository) scanCredentialAccessRow(rows *sql.Rows) (*models.CredentialAccess, error) {
	var access models.CredentialAccess
	var userIDsJSON, userGroupIDsJSON, credentialIDsJSON, globalCredentialIDsJSON, credentialGroupIDsJSON string
	var validFrom, validUntil sql.NullTime
	var createdAt, updatedAt string
	
	err := rows.Scan(
		&access.ID, &access.Name, &access.Description,
		&userIDsJSON, &userGroupIDsJSON,
		&credentialIDsJSON, &globalCredentialIDsJSON, &credentialGroupIDsJSON,
		&access.CanUse, &access.CanView, &access.CanManage,
		&validFrom, &validUntil, &access.IsActive,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal([]byte(userIDsJSON), &access.UserIDs)
	json.Unmarshal([]byte(userGroupIDsJSON), &access.UserGroupIDs)
	json.Unmarshal([]byte(credentialIDsJSON), &access.CredentialIDs)
	json.Unmarshal([]byte(globalCredentialIDsJSON), &access.GlobalCredentialIDs)
	json.Unmarshal([]byte(credentialGroupIDsJSON), &access.CredentialGroupIDs)
	
	if access.UserIDs == nil {
		access.UserIDs = []string{}
	}
	if access.UserGroupIDs == nil {
		access.UserGroupIDs = []string{}
	}
	if access.CredentialIDs == nil {
		access.CredentialIDs = []string{}
	}
	if access.GlobalCredentialIDs == nil {
		access.GlobalCredentialIDs = []string{}
	}
	if access.CredentialGroupIDs == nil {
		access.CredentialGroupIDs = []string{}
	}
	
	access.ValidFrom = getTime(validFrom)
	access.ValidUntil = getTime(validUntil)
	access.CreatedAt = parseTime(createdAt)
	access.UpdatedAt = parseTime(updatedAt)
	
	return &access, nil
}
