package storage

import (
	"database/sql"
	"time"

	"connext/internal/models"
)

// GlobalCredentialRepository handles global credential database operations
type GlobalCredentialRepository struct {
	db *Database
}

// NewGlobalCredentialRepository creates a new global credential repository
func NewGlobalCredentialRepository(db *Database) *GlobalCredentialRepository {
	return &GlobalCredentialRepository{db: db}
}

// Create creates a new global credential
func (r *GlobalCredentialRepository) Create(cred *models.GlobalCredential) error {
	_, err := r.db.db.Exec(`
		INSERT INTO global_credentials (id, name, username, auth_type, password, private_key, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, cred.ID, cred.Name, cred.Username, cred.AuthType, cred.Password, cred.PrivateKey,
		cred.Description, cred.CreatedAt, cred.UpdatedAt)

	return err
}

// GetByID gets a global credential by ID
func (r *GlobalCredentialRepository) GetByID(id string) (*models.GlobalCredential, error) {
	row := r.db.db.QueryRow(`
		SELECT id, name, username, auth_type, password, private_key, description, created_at, updated_at
		FROM global_credentials WHERE id = ?
	`, id)

	return r.scanCredential(row)
}

// GetAll gets all global credentials
func (r *GlobalCredentialRepository) GetAll() ([]*models.GlobalCredential, error) {
	rows, err := r.db.db.Query(`
		SELECT id, name, username, auth_type, password, private_key, description, created_at, updated_at
		FROM global_credentials ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []*models.GlobalCredential
	for rows.Next() {
		cred, err := r.scanCredentialRows(rows)
		if err != nil {
			return nil, err
		}
		creds = append(creds, cred)
	}

	return creds, nil
}

// Update updates a global credential
func (r *GlobalCredentialRepository) Update(cred *models.GlobalCredential) error {
	cred.UpdatedAt = time.Now()

	result, err := r.db.db.Exec(`
		UPDATE global_credentials SET name = ?, username = ?, auth_type = ?, 
		password = ?, private_key = ?, description = ?, updated_at = ?
		WHERE id = ?
	`, cred.Name, cred.Username, cred.AuthType, cred.Password, cred.PrivateKey,
		cred.Description, cred.UpdatedAt, cred.ID)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// Delete deletes a global credential
func (r *GlobalCredentialRepository) Delete(id string) error {
	result, err := r.db.db.Exec(`DELETE FROM global_credentials WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// scanCredential scans a credential from a row
func (r *GlobalCredentialRepository) scanCredential(row *sql.Row) (*models.GlobalCredential, error) {
	var cred models.GlobalCredential
	var password, privateKey, description sql.NullString

	err := row.Scan(
		&cred.ID, &cred.Name, &cred.Username, &cred.AuthType,
		&password, &privateKey, &description,
		&cred.CreatedAt, &cred.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	cred.Password = getString(password)
	cred.PrivateKey = getString(privateKey)
	cred.Description = getString(description)

	return &cred, nil
}

// scanCredentialRows scans a credential from rows
func (r *GlobalCredentialRepository) scanCredentialRows(rows *sql.Rows) (*models.GlobalCredential, error) {
	var cred models.GlobalCredential
	var password, privateKey, description sql.NullString

	err := rows.Scan(
		&cred.ID, &cred.Name, &cred.Username, &cred.AuthType,
		&password, &privateKey, &description,
		&cred.CreatedAt, &cred.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	cred.Password = getString(password)
	cred.PrivateKey = getString(privateKey)
	cred.Description = getString(description)

	return &cred, nil
}
