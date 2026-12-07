package middleware

import (
	"PatientService/utils"
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type contextKey string

const (
	TokenClaimsKey = contextKey("tokenClaims")
	UserIDKey      = contextKey("userID")
)

func ValidateTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := extractTokenFromHeader(r)
		if tokenString == "" {
			http.Error(w, "Missing authorization token", http.StatusUnauthorized)
			return
		}

		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			log.Println("error :", err)
			http.Error(w, "Invalid authorization token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Authorization", "Bearer "+tokenString)
		w.Header().Set("Content-Type", "application/json")

		// // Extract user_id from claims
		// userID := claims.UserID
		// if userID == "" {
		// 	http.Error(w, "User ID not found in token", http.StatusUnauthorized)
		// 	return
		// }

		// Inject claims + user ID into context
		ctx := context.WithValue(r.Context(), TokenClaimsKey, claims)
		// ctx = context.WithValue(ctx, UserIDKey, userID)

		// Pass request with new context to next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ValidateTokenWithOutRenew(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := extractTokenFromHeader(r)
		if tokenString == "" {
			fmt.Println("Missing authorization token")
			http.Error(w, "Missing authorization token", http.StatusUnauthorized)
			return
		}

		log.Println("ValidateTokenWithOutRenew\ntoken :", tokenString)
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid authorization token", http.StatusUnauthorized)
			return
		}

		role := claims.Role

		// if claims.Company != "2" && claims.Company != "14" {
		// 	log.Printf("Company ID is Not Match!")
		// 	return
		// }

		w.Header().Set("Content-Type", "application/json")

		ctx := r.Context()
		// ctx = context.WithValue(ctx, "tokenClaims", claims)
		ctx = context.WithValue(ctx, "userID", claims.Uuid)
		ctx = context.WithValue(ctx, "role", role)

		ctx = context.WithValue(ctx, "companyID", claims.Company)
		ctx = context.WithValue(ctx, "Company", claims.Company)
		ctx = context.WithValue(ctx, "branchID", claims.Branch)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func extractTokenFromHeader(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	// Check if the Authorization header has the format "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}

	return parts[1]
}
