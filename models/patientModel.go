package models

import "time"

type PatientsKYC struct {
	ID                int        `json:"id"`
	UUID              string     `json:"uuid"`
	MedicalReportFile string     `json:"aadhaar_file"`
	PatientID         string     `json:"patient_id"`
	Imgurl            string     `json:"img_url"`
	PatientName       string     `json:"p_name"`
	Contact           string     `json:"contact"`
	Email             string     `json:"email"`
	Sex               string     `json:"sex"`
	Age               string     `json:"age"`
	DOB               *time.Time `json:"dob"`
	Password          string     `json:"-"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type PatientResponse struct {
	ID          int        `json:"id"`
	PatientID   string     `json:"patient_id"`
	Imgurl      string     `json:"img_url"`
	PatientName string     `json:"p_name"`
	Contact     string     `json:"contact"`
	Email       string     `json:"email"`
	Sex         string     `json:"sex"`
	Age         string     `json:"age"`
	DOB         *time.Time `json:"dob"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type LoginReq struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	UUID      string    `json:"uuid"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LoginResponse struct {
	ID         int    `json:"id"`
	Email      string `json:"email"`
	IsVerified bool   `json:"is_verified"`
}

type Auth struct {
	Id        int       `json:"id"`
	UUID      string    `json:"uuid"`
	Token     string    `json:"token"`
	ExpiresAt string    `json:"expiresAt"`
	CreatedOn time.Time `json:"createdOn"`
}

type RefreshTokenRequest struct {
	UUID         string `json:"uuid"`
	RefreshToken string `json:"refreshToken"`
}

type TokenResponse struct {
	AccessToken string `json:"accessToken"`
}

type ValidateToken struct {
	Valid        bool   `json:"valid"`
	CurrentToken string `json:"current_token"`
	RenewedToken string `json:"renewed_token"`
	Error        string `json:"error"`
}
