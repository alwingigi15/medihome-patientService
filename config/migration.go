package config

import (
	"fmt"
)

func MigrationTable() error {

	db, err := Dbconnection()
	if err != nil {
		return fmt.Errorf("database Connection Error..!%v", err)
	}

	createAuthQuery := `
    CREATE TABLE IF NOT EXISTS auth_tokens (
   	id SERIAL PRIMARY KEY,
	uuid VARCHAR(36) UNIQUE NOT NULL,
	refreshtoken VARCHAR(255),
	expired_at TIMESTAMP,
    createdOn TIMESTAMP
	);`
	_, err = db.Exec(createAuthQuery)
	if err != nil {
		return fmt.Errorf("error creating token table: %v", err)
	}

	createLoginQuery := `
    CREATE TABLE IF NOT EXISTS login_credentials (
   	id SERIAL PRIMARY KEY,
	uuid VARCHAR(36) NOT NULL,
	userId			INT NOT NULL,
	email 			VARCHAR(255),
	password		VARCHAR(255) NOT NULL,
	role VARCHAR(255) NOT NULL,
    createdOn TIMESTAMP,
	updatedOn TIMESTAMP
	);`
	_, err = db.Exec(createLoginQuery)
	if err != nil {
		return fmt.Errorf("error creating login_credentials table: %v", err)
	}
	if _, err = db.Exec(`ALTER TABLE login_credentials ADD COLUMN IF NOT EXISTS username VARCHAR(255)`); err != nil {
		return fmt.Errorf("error adding username to login_credentials: %v", err)
	}

	createPatientsKYCQuery := `
    CREATE TABLE IF NOT EXISTS patients_kyc (
        id SERIAL PRIMARY KEY,
        uuid VARCHAR(36) NOT NULL,
        medical_report_file VARCHAR(255),
        patient_id VARCHAR(255) NOT NULL,
        img_url VARCHAR(255),
        patient_name VARCHAR(255),
        contact VARCHAR(20),
        email VARCHAR(255),
        sex VARCHAR(20),
        age VARCHAR(10),
        dob DATE,
        password VARCHAR(255),
        is_deleted BOOLEAN DEFAULT false,
        created_at TIMESTAMP,
        updated_at TIMESTAMP
    );`

	_, err = db.Exec(createPatientsKYCQuery)
	if err != nil {
		return fmt.Errorf("error creating patients_kyc table: %v", err)
	}
	if _, err = db.Exec(`ALTER TABLE patients_kyc ADD COLUMN IF NOT EXISTS password VARCHAR(255)`); err != nil {
		return fmt.Errorf("error adding password to patients_kyc: %v", err)
	}
	if _, err = db.Exec(`
CREATE OR REPLACE FUNCTION try_parse_patient_dob(value TEXT) RETURNS DATE
LANGUAGE plpgsql IMMUTABLE AS $function$
DECLARE parsed DATE;
BEGIN
	IF value IS NULL OR btrim(value) = '' THEN RETURN NULL; END IF;
	BEGIN
		IF value ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN
			parsed := to_date(value, 'YYYY-MM-DD');
			IF to_char(parsed, 'YYYY-MM-DD') = value THEN RETURN parsed; END IF;
		ELSIF value ~ '^[0-9]{2}/[0-9]{2}/[0-9]{4}$' THEN
			parsed := to_date(value, 'DD/MM/YYYY');
			IF to_char(parsed, 'DD/MM/YYYY') = value THEN RETURN parsed; END IF;
		ELSIF value ~ '^[0-9]{2}-[0-9]{2}-[0-9]{4}$' THEN
			parsed := to_date(value, 'DD-MM-YYYY');
			IF to_char(parsed, 'DD-MM-YYYY') = value THEN RETURN parsed; END IF;
		END IF;
	EXCEPTION WHEN OTHERS THEN RETURN NULL;
	END;
	RETURN NULL;
END;
$function$;
DO $migration$
BEGIN
	IF EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'patients_kyc'
		AND column_name = 'dob' AND data_type <> 'date'
	) THEN
		ALTER TABLE patients_kyc ALTER COLUMN dob TYPE DATE
		USING try_parse_patient_dob(dob::text);
	END IF;
END;
$migration$;
DROP FUNCTION try_parse_patient_dob(TEXT);
UPDATE patients_kyc
SET age = EXTRACT(YEAR FROM age(CURRENT_DATE, dob))::text
WHERE dob IS NOT NULL;`); err != nil {
		return fmt.Errorf("error converting patient date of birth: %v", err)
	}

	return nil
}
