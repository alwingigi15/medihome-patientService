package controller

import (
	"PatientService/models"
	"PatientService/repository"
	"PatientService/utils"
	"encoding/json"
	"log"
	"net/http"
)

type AuthHandler struct {
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	loginRequest := models.LoginReq{}

	err := json.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		utils.HandleError(w, err, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate email and password
	if loginRequest.Email == "" || loginRequest.Password == "" {
		utils.HandleError(w, nil, "Email and password are required", http.StatusBadRequest)
		return
	}

	authRepo := repository.AuthRepoInterface(&repository.AuthRepository{})
	driver, err := authRepo.GetPatientByEmail(loginRequest.Email)
	if err != nil {
		utils.HandleError(w, err, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// log.Println("Fetching patient by email:", loginRequest.Email)
	// DriverRepo := repository.DriverInterfaceRepository(&repository.DriverRepository{})
	// driver, err := DriverRepo.GetDriverByEmail(loginRequest.Email)
	// if err != nil {
	// 	log.Println("Error fetching driver:", err)
	// 	utils.HandleError(w, nil, "Invalid email", http.StatusUnauthorized)
	// 	return
	// }

	// log.Println("Entered password:", loginRequest.Password)
	// log.Println("Stored hash:", driver.Password)

	if !utils.CheckPasswordHash(loginRequest.Password, driver.Password) {
		log.Println("Password comparison failed.")
		utils.HandleError(w, nil, "Invalid password", http.StatusUnauthorized)
		return
	}

	// To Generate Access and Refresh Token
	accesstoken, refreshtoken, err := utils.GenerateToken(driver.UUID, driver.Email)
	if err != nil {
		utils.HandleError(w, err, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	err = authRepo.InsertToken(driver.UUID, refreshtoken)
	if err != nil {
		utils.HandleError(w, err, "Failed to save token", http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "Login successful", map[string]string{
		"access_token":  accesstoken,
		"refresh_token": refreshtoken,
	}, http.StatusOK)
}
