package repository

import (
	"PatientService/config"
	"PatientService/models"
	"PatientService/utils"
	"fmt"
	"log"
	"strings"
	"time"
)

var ErrEmailAlreadyRegistered = fmt.Errorf("email already registered")

type PatientsRepositoryInterface interface {
	EmailExists(string) (bool, error)
	CreatePatients(patient *models.PatientsKYC) (*models.PatientsKYC, error)
	UpdatePatients(models.PatientsKYC) bool
	GetPatientsByID(int) (models.PatientsKYC, error)
	GetAllPatients() ([]*models.PatientsKYC, error)
	DeletePatientsByID(int) error
}

type PatientRepository struct {
}

func (r *PatientRepository) EmailExists(email string) (bool, error) {
	db, err := config.Dbconnection()
	if err != nil {
		return false, fmt.Errorf("database connection error: %w", err)
	}
	var exists bool
	err = db.QueryRow(`SELECT EXISTS (SELECT 1 FROM login_credentials WHERE lower(email) = lower($1))`, strings.TrimSpace(email)).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("error checking registered email: %w", err)
	}
	return exists, nil
}

func (r *PatientRepository) CreatePatients(patient *models.PatientsKYC) (*models.PatientsKYC, error) {
	db, err := config.Dbconnection()
	if err != nil {
		return nil, fmt.Errorf("database connection error: %w", err)
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error starting patient creation transaction: %w", err)
	}
	defer tx.Rollback()
	if patient.DOB != nil {
		patient.Age = fmt.Sprint(utils.CalculateAge(*patient.DOB))
	}
	patient.Email = strings.ToLower(strings.TrimSpace(patient.Email))
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext(lower($1)))`, patient.Email); err != nil {
		return nil, fmt.Errorf("error locking patient email: %w", err)
	}
	var emailExists bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM login_credentials WHERE lower(email) = lower($1))`, patient.Email).Scan(&emailExists); err != nil {
		return nil, fmt.Errorf("error checking registered email: %w", err)
	}
	if emailExists {
		return nil, ErrEmailAlreadyRegistered
	}
	err = tx.QueryRow(`INSERT INTO patients_kyc
		(uuid, medical_report_file, patient_id, img_url, patient_name, contact, email, sex, age, dob, password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
		RETURNING id, created_at, updated_at`, patient.UUID, patient.MedicalReportFile,
		patient.PatientID, patient.Imgurl, patient.PatientName, patient.Contact,
		patient.Email, patient.Sex, patient.Age, patient.DOB, patient.Password).Scan(
		&patient.ID, &patient.CreatedAt, &patient.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("error creating patient: %w", err)
	}
	_, err = tx.Exec(`INSERT INTO login_credentials (uuid, userId, username, email, password, role, createdOn, updatedOn)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)`, patient.UUID, patient.ID, patient.PatientName,
		patient.Email, patient.Password, "patient", time.Now())
	if err != nil {
		return nil, fmt.Errorf("error creating patient login credentials: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error saving patient and login credentials: %w", err)
	}
	return patient, nil
}

func (r *PatientRepository) UpdatePatients(patient models.PatientsKYC) bool {
	db, err := config.Dbconnection()
	if err != nil {
		return false
	}
	if patient.DOB != nil {
		patient.Age = fmt.Sprint(utils.CalculateAge(*patient.DOB))
	}
	result, err := db.Exec(`UPDATE patients_kyc SET uuid=$1, medical_report_file=$2, patient_id=$3,
		img_url=$4, patient_name=$5, contact=$6, email=$7, sex=$8, age=$9, dob=$10,
		updated_at=NOW() WHERE id=$11 AND is_deleted=FALSE`, patient.UUID, patient.MedicalReportFile,
		patient.PatientID, patient.Imgurl, patient.PatientName, patient.Contact, patient.Email,
		patient.Sex, patient.Age, patient.DOB, patient.ID)
	if err != nil {
		return false
	}
	rows, err := result.RowsAffected()
	return err == nil && rows > 0
}

func (r *PatientRepository) GetPatientsByID(id int) (models.PatientsKYC, error) {
	db, err := config.Dbconnection()
	if err != nil {
		return models.PatientsKYC{}, fmt.Errorf("database connection error: %w", err)
	}
	var patient models.PatientsKYC
	err = db.QueryRow(`SELECT id, uuid, medical_report_file, patient_id, img_url, patient_name,
		contact, email, sex, age, dob, created_at, updated_at
		FROM patients_kyc WHERE id=$1`, id).Scan(&patient.ID, &patient.UUID,
		&patient.MedicalReportFile, &patient.PatientID, &patient.Imgurl, &patient.PatientName,
		&patient.Contact, &patient.Email, &patient.Sex, &patient.Age,
		&patient.DOB, &patient.CreatedAt, &patient.UpdatedAt)
	if err != nil {
		return models.PatientsKYC{}, fmt.Errorf("error fetching patient: %w", err)
	}
	if patient.DOB != nil {
		patient.Age = fmt.Sprint(utils.CalculateAge(*patient.DOB))
	}
	return patient, nil
}

func (r *PatientRepository) GetAllPatients() ([]*models.PatientsKYC, error) {
	db, err := config.Dbconnection()
	if err != nil {
		return nil, fmt.Errorf("database connection error: %w", err)
	}
	rows, err := db.Query(`SELECT id, uuid, medical_report_file, patient_id, img_url,
		patient_name, contact, email, sex, age, dob, created_at, updated_at
		FROM patients_kyc ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("error fetching patients: %w", err)
	}
	defer rows.Close()
	patients := make([]*models.PatientsKYC, 0)
	for rows.Next() {
		patient := new(models.PatientsKYC)
		if err := rows.Scan(&patient.ID, &patient.UUID, &patient.MedicalReportFile,
			&patient.PatientID, &patient.Imgurl, &patient.PatientName, &patient.Contact,
			&patient.Email, &patient.Sex, &patient.Age, &patient.DOB,
			&patient.CreatedAt, &patient.UpdatedAt); err != nil {
			return nil, fmt.Errorf("error reading patient: %w", err)
		}
		if patient.DOB != nil {
			patient.Age = fmt.Sprint(utils.CalculateAge(*patient.DOB))
		}
		patients = append(patients, patient)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading patients: %w", err)
	}
	return patients, nil
}

func (r *PatientRepository) DeletePatientsByID(id int) error {
	db, err := config.Dbconnection()
	if err != nil {
		log.Println("Database connection error:", err)
		return err
	}

	result, err := db.Exec(`UPDATE patients_kyc SET is_deleted = TRUE
		WHERE id = $1 AND is_deleted = FALSE`, id)
	if err != nil {
		log.Println("Error updating patient for deletion:", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Println("Error getting rows affected:", err)
		return err
	}
	if rowsAffected == 0 {
		log.Printf("No patient found with ID %d or already deleted", id)
		return fmt.Errorf("no patient found with ID %d", id)
	}

	return nil
}
