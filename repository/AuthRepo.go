package repository

import (
	"PatientService/config"
	"PatientService/models"
	"PatientService/utils"
	"database/sql"
	"fmt"
	"time"
)

type AuthRepoInterface interface {
	GetPatientByEmail(string) (*models.LoginReq, error)
	InsertToken(string, string) error
	FindByToken(string) (*models.Auth, error)
	GetTokenByUUID(string) (string, error)
	FetchRefreshTokenByUUID(string) (string, error)
}

type AuthRepository struct {
}

func (r *AuthRepository) GetPatientByEmail(email string) (*models.LoginReq, error) {
	myDb, err := config.Dbconnection()
	if err != nil {
		return nil, fmt.Errorf("database connection error: %w", err)
	}
	var patient models.LoginReq
	err = myDb.QueryRow(`SELECT id, uuid, userid, email, password, role, createdon, updatedon
		FROM login_credentials WHERE email = $1`, email).Scan(
		&patient.ID, &patient.UUID, &patient.UserID, &patient.Email, &patient.Password,
		&patient.Role, &patient.CreatedAt, &patient.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("error fetching patient by email: %w", err)
	}
	return &patient, nil
}

func (r *AuthRepository) InsertToken(uuid string, token string) error {
	myDb, err := config.Dbconnection()
	if err != nil {
		return fmt.Errorf("database connection error: %w", err)
	}

	// Loop to ensure a unique 6-digit UUID is generated
	for {
		// Check if the UUID already exists in the database
		var count int
		checkQuery := "SELECT COUNT(*) FROM auth_tokens WHERE uuid = $1"
		err = myDb.QueryRow(checkQuery, uuid).Scan(&count)
		if err != nil {
			return fmt.Errorf("error checking for existing UUID: %w", err)
		}

		if count == 0 {
			break // UUID is unique, exit the loop
		}

		// If the UUID exists, generate a new one
		uuid = utils.GenerateCustomUIN()
	}

	expiresAt := time.Now().Add(time.Hour * 24 * 30)

	query := `	INSERT INTO auth_tokens (uuid, refreshtoken, createdon, expired_at)
				VALUES ($1, $2, NOW(),$3)
				ON CONFLICT (uuid) 
				DO UPDATE SET refreshtoken = EXCLUDED.refreshtoken, expired_at = EXCLUDED.expired_at `

	_, err = myDb.Exec(query, uuid, token, expiresAt)
	if err != nil {
		return fmt.Errorf("error inserting token into Auth_tokens table: %w", err)
	}

	return nil
}

// FindByToken retrieves an auth token record by its refresh token
func (r *AuthRepository) FindByToken(refreshToken string) (*models.Auth, error) {
	myDb, err := config.Dbconnection()
	if err != nil {
		return nil, fmt.Errorf("database connection error: %w", err)
	}

	var authToken models.Auth

	query := "SELECT id, uuid, refreshtoken, expired_at, createdon FROM auth_tokens WHERE refreshtoken = $1"
	err = myDb.QueryRow(query, refreshToken).Scan(&authToken.Id, &authToken.UUID, &authToken.Token, &authToken.ExpiresAt, &authToken.CreatedOn)
	if err != nil {
		if err == sql.ErrNoRows {
			// No result found, return nil without an error
			return nil, nil
		}
		// Some other error occurred
		return nil, fmt.Errorf("error finding token: %w", err)
	}

	return &authToken, nil
}

func (r *AuthRepository) GetTokenByUUID(uuid string) (string, error) {
	myDb, err := config.Dbconnection()
	if err != nil {
		return "", fmt.Errorf("database connection error: %w", err)
	}

	var token string
	err = myDb.QueryRow("SELECT refreshtoken FROM auth_tokens WHERE uuid = $1", uuid).Scan(&token)
	if err != nil {
		return "", fmt.Errorf("error fetching token: %w", err)
	}
	return token, nil
}

func (r *AuthRepository) FetchRefreshTokenByUUID(uuid string) (string, error) {
	myDb, err := config.Dbconnection()
	if err != nil {
		return "", fmt.Errorf("database connection error: %w", err)
	}

	var refreshToken string
	query := `SELECT refreshtoken FROM auth_tokens WHERE uuid = $1`

	err = myDb.QueryRow(query, uuid).Scan(&refreshToken)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no refresh token found for UUID: %s", uuid)
		}
		return "", fmt.Errorf("error fetching refresh token: %w", err)
	}

	return refreshToken, nil
}
