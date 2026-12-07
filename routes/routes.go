package routes

import (
	"PatientService/controller"
	"PatientService/utils/middleware"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func MasterRoutes(router *mux.Router) {
	masterRoutes := router.PathPrefix("/master").Subrouter()

	registerLoginRoutes(masterRoutes)
	registerPatientsRoutes(masterRoutes)
}

// Register attaches the service's HTTP endpoints to a new router.
func Register(db *sql.DB) http.Handler {
	router := mux.NewRouter()
	MasterRoutes(router)
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, "PatientService is running")
	})
	return router
}

func registerLoginRoutes(routes *mux.Router) {
	AuthRoutes := routes.PathPrefix("/login").Subrouter()
	AuthHandler := &controller.AuthHandler{}

	AuthRoutes.Handle("/patientlogin", http.HandlerFunc(AuthHandler.LoginHandler)).Methods("POST")
}

func registerPatientsRoutes(routes *mux.Router) {
	PatientRoutes := routes.PathPrefix("/patient").Subrouter()
	PatientHandler := &controller.PatientHandler{}

	PatientRoutes.Handle("/add", http.HandlerFunc(PatientHandler.CreatePatients)).Methods("POST")
	PatientRoutes.Handle("/update", middleware.ValidateTokenWithOutRenew(http.HandlerFunc(PatientHandler.UpdatePatients))).Methods("PUT")
	PatientRoutes.Handle("/getbyid", middleware.ValidateTokenWithOutRenew(http.HandlerFunc(PatientHandler.GetPatientsByID))).Methods("GET")
	PatientRoutes.Handle("/getall", middleware.ValidateTokenWithOutRenew(http.HandlerFunc(PatientHandler.GetAllPatients))).Methods("GET")
	PatientRoutes.Handle("/delete", middleware.ValidateTokenWithOutRenew(http.HandlerFunc(PatientHandler.DeletePatientByID))).Methods("DELETE")
}
