package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"connext/internal/models"
)

// UserRepository handles user database operations
type UserRepository struct {
	db *Database
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *Database) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *models.User) error {
	rolesJSON, _ := json.Marshal(user.Roles)

	_, err := r.db.db.Exec(`
		INSERT INTO users (id, username, email, password_hash, display_name, roles, is_active, mfa_enabled, mfa_secret, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, user.ID, user.Username, user.Email, user.PasswordHash, user.DisplayName,
		string(rolesJSON), user.IsActive, user.MFAEnabled, user.MFASecret,
		user.CreatedAt, user.UpdatedAt)

	return err
}

// GetByID gets a user by ID
func (r *UserRepository) GetByID(id string) (*models.User, error) {
	row := r.db.db.QueryRow(`
		SELECT id, username, email, password_hash, display_name, roles, is_active, mfa_enabled, mfa_secret, created_at, updated_at, last_login_at
		FROM users WHERE id = ?
	`, id)

	return r.scanUser(row)
}

// GetByUsername gets a user by username
func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	row := r.db.db.QueryRow(`
		SELECT id, username, email, password_hash, display_name, roles, is_active, mfa_enabled, mfa_secret, created_at, updated_at, last_login_at
		FROM users WHERE username = ?
	`, username)

	return r.scanUser(row)
}

// GetAll gets all users
func (r *UserRepository) GetAll() ([]*models.User, error) {
	rows, err := r.db.db.Query(`
		SELECT id, username, email, password_hash, display_name, roles, is_active, mfa_enabled, mfa_secret, created_at, updated_at, last_login_at
		FROM users ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user, err := r.scanUserRows(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// Update updates a user
func (r *UserRepository) Update(user *models.User) error {
	rolesJSON, _ := json.Marshal(user.Roles)
	user.UpdatedAt = time.Now()

	_, err := r.db.db.Exec(`
		UPDATE users SET username = ?, email = ?, password_hash = ?, display_name = ?, 
		roles = ?, is_active = ?, mfa_enabled = ?, mfa_secret = ?, updated_at = ?, last_login_at = ?
		WHERE id = ?
	`, user.Username, user.Email, user.PasswordHash, user.DisplayName,
		string(rolesJSON), user.IsActive, user.MFAEnabled, user.MFASecret,
		user.UpdatedAt, nullTime(user.LastLoginAt), user.ID)

	return err
}

// Delete deletes a user
func (r *UserRepository) Delete(id string) error {
	result, err := r.db.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// UpdateLastLogin updates the last login time
func (r *UserRepository) UpdateLastLogin(id string) error {
	_, err := r.db.db.Exec(`UPDATE users SET last_login_at = ? WHERE id = ?`, time.Now(), id)
	return err
}

// Exists checks if a username exists
func (r *UserRepository) Exists(username string) (bool, error) {
	var count int
	err := r.db.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&count)
	return count > 0, err
}

// scanUser scans a user from a row
func (r *UserRepository) scanUser(row *sql.Row) (*models.User, error) {
	var user models.User
	var rolesJSON string
	var lastLoginAt sql.NullTime

	err := row.Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.DisplayName,
		&rolesJSON, &user.IsActive, &user.MFAEnabled, &user.MFASecret,
		&user.CreatedAt, &user.UpdatedAt, &lastLoginAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(rolesJSON), &user.Roles)
	user.LastLoginAt = getTime(lastLoginAt)

	return &user, nil
}

// scanUserRows scans a user from rows
func (r *UserRepository) scanUserRows(rows *sql.Rows) (*models.User, error) {
	var user models.User
	var rolesJSON string
	var lastLoginAt sql.NullTime

	err := rows.Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.DisplayName,
		&rolesJSON, &user.IsActive, &user.MFAEnabled, &user.MFASecret,
		&user.CreatedAt, &user.UpdatedAt, &lastLoginAt,
	)
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(rolesJSON), &user.Roles)
	user.LastLoginAt = getTime(lastLoginAt)

	return &user, nil
}
