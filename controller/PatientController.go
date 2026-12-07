package controller

import (
	"PatientService/models"
	"PatientService/repository"
	"PatientService/utils"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type PatientHandler struct {
}

func (h *PatientHandler) CreatePatients(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if recovered := recover(); recovered != nil {
			utils.HandleError(w, fmt.Errorf("%v", recovered), "Panic recovered", http.StatusInternalServerError)
		}
	}()

	if err := r.ParseMultipartForm(100 << 20); err != nil {
		http.Error(w, "File size too large", http.StatusBadRequest)
		return
	}

	name := r.FormValue("full_name")
	gender := r.FormValue("gender")
	contact := r.FormValue("contact_number")
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}
	patientRepo := repository.PatientsRepositoryInterface(&repository.PatientRepository{})
	if exists, err := patientRepo.EmailExists(email); err != nil {
		utils.HandleError(w, err, "Failed to check email registration", http.StatusInternalServerError)
		return
	} else if exists {
		http.Error(w, "This email is already registered. Please try to log in.", http.StatusConflict)
		return
	}
	password := r.FormValue("password")
	dob, err := utils.ParseDateOfBirth(r.FormValue("date_of_birth"))
	if err != nil || dob.After(time.Now()) {
		http.Error(w, "Invalid date of birth; use YYYY-MM-DD or DD/MM/YYYY and provide a date that is not in the future", http.StatusBadRequest)
		return
	}
	if password == "" {
		http.Error(w, "Password is required", http.StatusBadRequest)
		return
	}
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		utils.HandleError(w, err, "Failed to process password", http.StatusInternalServerError)
		return
	}
	patientID := r.FormValue("patient_id")
	if patientID == "" {
		patientID = utils.GenerateCustomUIN()
	}

	imgFileURL, err := utils.HandleOptionalFileUpload(r, "imgupload")
	if err != nil {
		http.Error(w, "Error uploading image: "+err.Error(), http.StatusBadRequest)
		return
	}

	medicalReportURL, err := utils.HandleOptionalFileUpload(r, "medical_report_file")
	if err != nil {
		http.Error(w, "Error uploading medical report: "+err.Error(), http.StatusBadRequest)
		return
	}

	log.Println("Patient files uploaded successfully")
	patientReq := models.PatientsKYC{
		UUID:              utils.GenerateCustomUIN(),
		MedicalReportFile: medicalReportURL,
		PatientID:         patientID,
		Imgurl:            imgFileURL,
		PatientName:       name,
		Contact:           contact,
		Email:             email,
		Sex:               gender,
		Age:               strconv.Itoa(utils.CalculateAge(*dob)),
		DOB:               dob,
		Password:          hashedPassword,
	}

	if _, err := patientRepo.CreatePatients(&patientReq); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyRegistered) {
			http.Error(w, "This email is already registered. Please try to log in.", http.StatusConflict)
			return
		}
		utils.HandleError(w, err, "failed to create Patient !!", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("Patient Added Successfully"))
}

func (h *PatientHandler) UpdatePatients(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if recovered := recover(); recovered != nil {
			utils.HandleError(w, fmt.Errorf("%v", recovered), "Panic recovered", http.StatusInternalServerError)
		}
	}()

	if err := r.ParseMultipartForm(100 << 20); err != nil {
		http.Error(w, "File size too large", http.StatusBadRequest)
		return
	}

	idStr := r.FormValue("id")
	if idStr == "" {
		idStr = r.URL.Query().Get("id")
	}
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid patient ID", http.StatusBadRequest)
		return
	}

	patientRepo := repository.PatientsRepositoryInterface(&repository.PatientRepository{})
	patient, err := patientRepo.GetPatientsByID(id)
	if err != nil {
		utils.HandleError(w, err, "Patient not found", http.StatusNotFound)
		return
	}

	if value := r.FormValue("full_name"); value != "" {
		patient.PatientName = value
	}
	if value := r.FormValue("gender"); value != "" {
		patient.Sex = value
	}
	if value := r.FormValue("contact_number"); value != "" {
		patient.Contact = value
	}
	if value := r.FormValue("email"); value != "" {
		patient.Email = value
	}
	if value := r.FormValue("date_of_birth"); value != "" {
		dob, err := utils.ParseDateOfBirth(value)
		if err != nil || dob.After(time.Now()) {
			http.Error(w, "Invalid date of birth; use YYYY-MM-DD or DD/MM/YYYY and provide a date that is not in the future", http.StatusBadRequest)
			return
		}
		patient.DOB = dob
	}
	if patient.DOB != nil {
		patient.Age = strconv.Itoa(utils.CalculateAge(*patient.DOB))
	}
	if value := r.FormValue("patient_id"); value != "" {
		patient.PatientID = value
	}

	imgFileURL, err := utils.HandleOptionalFileUpload(r, "imgupload")
	if err != nil {
		http.Error(w, "Error uploading image: "+err.Error(), http.StatusBadRequest)
		return
	}
	if imgFileURL != "" {
		patient.Imgurl = imgFileURL
	}

	medicalReportURL, err := utils.HandleOptionalFileUpload(r, "medical_report_file")
	if err != nil {
		http.Error(w, "Error uploading medical report: "+err.Error(), http.StatusBadRequest)
		return
	}
	if medicalReportURL != "" {
		patient.MedicalReportFile = medicalReportURL
	}

	if !patientRepo.UpdatePatients(patient) {
		http.Error(w, "Failed to update patient", http.StatusNotFound)
		return
	}

	utils.SuccessResponse(w, "Patient Updated Successfully", patient, http.StatusOK)

}

func (h *PatientHandler) GetPatientsByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing 'id' query parameter", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Field ID", http.StatusBadGateway)
		return
	}

	PatientRepo := repository.PatientsRepositoryInterface(&repository.PatientRepository{})
	patient, err := PatientRepo.GetPatientsByID(id)
	if err != nil {
		http.Error(w, "Error Geting Driver details:", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(patient)

}

func (h *PatientHandler) GetAllPatients(w http.ResponseWriter, r *http.Request) {
	PatientRepo := repository.PatientsRepositoryInterface(&repository.PatientRepository{})

	patient, err := PatientRepo.GetAllPatients()
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch All Patient", http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "All Patient Fetched Successfully", patient, http.StatusOK)

}

func (h *PatientHandler) DeletePatientByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing 'id' query parameter", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.HandleError(w, err, "Invalid id", http.StatusBadRequest)
		return
	}

	PatientRepo := repository.PatientsRepositoryInterface(&repository.PatientRepository{})
	err = PatientRepo.DeletePatientsByID(id)
	if err != nil {
		utils.HandleError(w, err, "Failed to delete patient", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Patient deleted successfully"))

}
