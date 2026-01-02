package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"connext/internal/models"
)

// SSHTargetRepository handles SSH target database operations
type SSHTargetRepository struct {
	db *Database
}

// NewSSHTargetRepository creates a new SSH target repository
func NewSSHTargetRepository(db *Database) *SSHTargetRepository {
	return &SSHTargetRepository{db: db}
}

// Create creates a new SSH target
func (r *SSHTargetRepository) Create(target *models.SSHTarget) error {
	labelsJSON, _ := json.Marshal(target.Labels)

	_, err := r.db.db.Exec(`
		INSERT INTO ssh_targets (id, name, hostname, port, description, labels, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, target.ID, target.Name, target.Hostname, target.Port, target.Description,
		string(labelsJSON), target.IsActive, target.CreatedAt, target.UpdatedAt)

	return err
}

// GetByID gets an SSH target by ID
func (r *SSHTargetRepository) GetByID(id string) (*models.SSHTarget, error) {
	row := r.db.db.QueryRow(`
		SELECT id, name, hostname, port, description, labels, is_active, created_at, updated_at
		FROM ssh_targets WHERE id = ?
	`, id)

	return r.scanTarget(row)
}

// GetAll gets all SSH targets
func (r *SSHTargetRepository) GetAll() ([]*models.SSHTarget, error) {
	rows, err := r.db.db.Query(`
		SELECT id, name, hostname, port, description, labels, is_active, created_at, updated_at
		FROM ssh_targets ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []*models.SSHTarget
	for rows.Next() {
		target, err := r.scanTargetRows(rows)
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}

	return targets, nil
}

// GetActive gets all active SSH targets
func (r *SSHTargetRepository) GetActive() ([]*models.SSHTarget, error) {
	rows, err := r.db.db.Query(`
		SELECT id, name, hostname, port, description, labels, is_active, created_at, updated_at
		FROM ssh_targets WHERE is_active = 1 ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []*models.SSHTarget
	for rows.Next() {
		target, err := r.scanTargetRows(rows)
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}

	return targets, nil
}

// Update updates an SSH target
func (r *SSHTargetRepository) Update(target *models.SSHTarget) error {
	labelsJSON, _ := json.Marshal(target.Labels)
	target.UpdatedAt = time.Now()

	result, err := r.db.db.Exec(`
		UPDATE ssh_targets SET name = ?, hostname = ?, port = ?, description = ?, 
		labels = ?, is_active = ?, updated_at = ?
		WHERE id = ?
	`, target.Name, target.Hostname, target.Port, target.Description,
		string(labelsJSON), target.IsActive, target.UpdatedAt, target.ID)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// Delete deletes an SSH target
func (r *SSHTargetRepository) Delete(id string) error {
	result, err := r.db.db.Exec(`DELETE FROM ssh_targets WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// SetActive sets the active status of an SSH target
func (r *SSHTargetRepository) SetActive(id string, active bool) error {
	_, err := r.db.db.Exec(`UPDATE ssh_targets SET is_active = ?, updated_at = ? WHERE id = ?`,
		active, time.Now(), id)
	return err
}

// scanTarget scans a target from a row
func (r *SSHTargetRepository) scanTarget(row *sql.Row) (*models.SSHTarget, error) {
	var target models.SSHTarget
	var labelsJSON string
	var description sql.NullString

	err := row.Scan(
		&target.ID, &target.Name, &target.Hostname, &target.Port, &description,
		&labelsJSON, &target.IsActive, &target.CreatedAt, &target.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	target.Description = getString(description)
	json.Unmarshal([]byte(labelsJSON), &target.Labels)
	if target.Labels == nil {
		target.Labels = make(map[string]string)
	}

	return &target, nil
}

// scanTargetRows scans a target from rows
func (r *SSHTargetRepository) scanTargetRows(rows *sql.Rows) (*models.SSHTarget, error) {
	var target models.SSHTarget
	var labelsJSON string
	var description sql.NullString

	err := rows.Scan(
		&target.ID, &target.Name, &target.Hostname, &target.Port, &description,
		&labelsJSON, &target.IsActive, &target.CreatedAt, &target.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	target.Description = getString(description)
	json.Unmarshal([]byte(labelsJSON), &target.Labels)
	if target.Labels == nil {
		target.Labels = make(map[string]string)
	}

	return &target, nil
}

// SSHCredentialRepository handles SSH credential database operations
type SSHCredentialRepository struct {
	db *Database
}

// NewSSHCredentialRepository creates a new SSH credential repository
func NewSSHCredentialRepository(db *Database) *SSHCredentialRepository {
	return &SSHCredentialRepository{db: db}
}

// Create creates a new SSH credential
func (r *SSHCredentialRepository) Create(cred *models.SSHCredential) error {
	_, err := r.db.db.Exec(`
		INSERT INTO ssh_credentials (id, target_id, username, auth_type, password, private_key, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, cred.ID, cred.TargetID, cred.Username, cred.AuthType, cred.Password, cred.PrivateKey, cred.CreatedAt)

	return err
}

// GetByTargetAndUsername gets a credential by target and username
func (r *SSHCredentialRepository) GetByTargetAndUsername(targetID, username string) (*models.SSHCredential, error) {
	row := r.db.db.QueryRow(`
		SELECT id, target_id, username, auth_type, password, private_key, created_at
		FROM ssh_credentials WHERE target_id = ? AND username = ?
	`, targetID, username)

	var cred models.SSHCredential
	var password, privateKey sql.NullString

	err := row.Scan(&cred.ID, &cred.TargetID, &cred.Username, &cred.AuthType,
		&password, &privateKey, &cred.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	cred.Password = getString(password)
	cred.PrivateKey = getString(privateKey)

	return &cred, nil
}

// Delete deletes a credential
func (r *SSHCredentialRepository) Delete(id string) error {
	_, err := r.db.db.Exec(`DELETE FROM ssh_credentials WHERE id = ?`, id)
	return err
}

// DeleteByTarget deletes all credentials for a target
func (r *SSHCredentialRepository) DeleteByTarget(targetID string) error {
	_, err := r.db.db.Exec(`DELETE FROM ssh_credentials WHERE target_id = ?`, targetID)
	return err
}

// GetByTarget gets all credentials for a target
func (r *SSHCredentialRepository) GetByTarget(targetID string) ([]*models.SSHCredential, error) {
	rows, err := r.db.db.Query(`
		SELECT id, target_id, username, auth_type, password, private_key, created_at
		FROM ssh_credentials WHERE target_id = ? ORDER BY username ASC
	`, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []*models.SSHCredential
	for rows.Next() {
		var cred models.SSHCredential
		var password, privateKey sql.NullString

		err := rows.Scan(&cred.ID, &cred.TargetID, &cred.Username, &cred.AuthType,
			&password, &privateKey, &cred.CreatedAt)
		if err != nil {
			return nil, err
		}

		cred.Password = getString(password)
		cred.PrivateKey = getString(privateKey)
		creds = append(creds, &cred)
	}

	return creds, nil
}

// Update updates a credential
func (r *SSHCredentialRepository) Update(cred *models.SSHCredential) error {
	_, err := r.db.db.Exec(`
		UPDATE ssh_credentials SET username = ?, auth_type = ?, password = ?, private_key = ?
		WHERE id = ?
	`, cred.Username, cred.AuthType, cred.Password, cred.PrivateKey, cred.ID)
	return err
}

// GetByID gets a credential by ID
func (r *SSHCredentialRepository) GetByID(id string) (*models.SSHCredential, error) {
	row := r.db.db.QueryRow(`
		SELECT id, target_id, username, auth_type, password, private_key, created_at
		FROM ssh_credentials WHERE id = ?
	`, id)

	var cred models.SSHCredential
	var password, privateKey sql.NullString

	err := row.Scan(&cred.ID, &cred.TargetID, &cred.Username, &cred.AuthType,
		&password, &privateKey, &cred.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	cred.Password = getString(password)
	cred.PrivateKey = getString(privateKey)

	return &cred, nil
}
