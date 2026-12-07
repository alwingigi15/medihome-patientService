package utils

import (
	"PatientService/config"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
)

type CustomClaims struct {
	Uuid    string
	Company string
	Branch  string
	Role    string
	jwt.StandardClaims
}

// func Generate6DigitUUID() string {
// 	rand.Seed(uint64(time.Now().UnixNano()))
// 	return fmt.Sprintf("%06d", rand.Intn(1000000))
// }

func GenerateCustomUIN() string {
	now := time.Now()
	dateStr := now.Format("20060102") // YYYYMMDD
	rand.Seed(time.Now().UnixNano())  // Use int64, not uint64
	randomNum := rand.Intn(1000000)   // Generate a 6-digit number
	return fmt.Sprintf("%s%06d", dateStr, randomNum)
}

func ParseDateOfBirth(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, fmt.Errorf("date of birth is required")
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006", "02-01-2006"} {
		if dob, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return &dob, nil
		}
	}
	return nil, fmt.Errorf("invalid date of birth: use YYYY-MM-DD or DD/MM/YYYY")
}

func CalculateAge(dob time.Time) int {
	today := time.Now()
	age := today.Year() - dob.Year()
	if today.Month() < dob.Month() || (today.Month() == dob.Month() && today.Day() < dob.Day()) {
		age--
	}
	return age
}

func GenerateToken(uuid string, email string) (string, string, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("Failed to load configuration:", err)
		return "", "", err
	}
	now := time.Now()

	//Access token
	accessClaims := CustomClaims{
		Uuid: uuid,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: now.Add(time.Hour * 24).Unix(),
		},
	}

	accesstoken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accesstoken.SignedString([]byte(cfg.JwtSecret))
	if err != nil {
		fmt.Println("Failed to set access token")
		return "", "", err
	}

	// Refresh token
	refreshClaims := CustomClaims{
		Uuid: uuid,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: now.Add(time.Hour * 24 * 30).Unix(),
		},
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(cfg.JwtSecret))
	if err != nil {
		fmt.Println("Failed to sign refresh token")
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}

func RenewToken(uuid string) (string, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("Failed to load configuration:", err)
		return "", err
	}
	now := time.Now()
	claims := CustomClaims{
		Uuid: uuid,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: now.Add(time.Hour * 24).Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.JwtSecret))
	if err != nil {
		fmt.Println("Failed JWT setup")
		return "", err
	}
	fmt.Println("JWT token successfully renewed")
	return tokenString, nil
}

func GetFloat64Value(nullFloat sql.NullFloat64) (float64, error) {
	if !nullFloat.Valid {
		return 0, fmt.Errorf("value is NULL")
	}
	return nullFloat.Float64, nil
}

// ToNullFloat64 converts a float64 value into sql.NullFloat64
func ToNullFloat64(value float64) sql.NullFloat64 {
	if value == 0 {
		return sql.NullFloat64{Valid: false} // Represent NULL
	}
	return sql.NullFloat64{Float64: value, Valid: true}
}

func DistanceCalculation(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth radius in km
	dLat := (lat2 - lat1) * (math.Pi / 180)
	dLon := (lon2 - lon1) * (math.Pi / 180)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*(math.Pi/180))*math.Cos(lat2*(math.Pi/180))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func CalculateTripDuration(startTime, endTime time.Time) string {
	// Ensure both times are in the same timezone
	startTimeUTC := startTime.UTC()
	endTimeUTC := endTime.UTC()

	var duration time.Duration

	// Check if times are in the correct order
	if endTimeUTC.Before(startTimeUTC) {
		fmt.Println("Warning: End time is before start time. Using absolute duration.")
		// Use the absolute duration
		duration = startTimeUTC.Sub(endTimeUTC)
	} else {
		duration = endTimeUTC.Sub(startTimeUTC)
	}

	// Convert to a PostgreSQL-compatible string format for INTERVAL
	// Format: 'HH:MM:SS'
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60

	// Check for excessive values that might cause PostgreSQL interval overflow
	if hours > 10000 {
		fmt.Println("Warning: Duration too large, capping at 10000 hours")
		hours = 10000
		minutes = 0
		seconds = 0
	}

	return fmt.Sprintf("%d:%d:%d", hours, minutes, seconds)
}

func UploadFileInSpace(file io.Reader, handler *multipart.FileHeader) (string, error) {

	cfg, err := config.LoadConfig()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	// Supabase configuration
	supabaseURL := strings.TrimRight(cfg.SupabaseURL, "/")
	secretKey := cfg.SupabaseSecretKey
	bucket := cfg.SupabaseBucket

	if supabaseURL == "" || secretKey == "" || bucket == "" {
		return "", fmt.Errorf("supabase configuration is missing")
	}

	// Generate unique filename
	fileName := fmt.Sprintf(
		"%d-%s",
		time.Now().UnixNano(),
		filepath.Base(handler.Filename),
	)

	// Storage folder
	filePath := "uploads/" + fileName

	// Escape bucket and file path
	escapedPath := strings.Join([]string{
		"uploads",
		url.PathEscape(fileName),
	}, "/")

	// Supabase upload URL
	uploadURL := fmt.Sprintf(
		"%s/storage/v1/object/%s/%s",
		supabaseURL,
		url.PathEscape(bucket),
		escapedPath,
	)

	// Get file content type
	contentType := handler.Header.Get("Content-Type")

	if contentType == "" {
		contentType = mime.TypeByExtension(
			filepath.Ext(handler.Filename),
		)
	}

	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Create upload request
	req, err := http.NewRequest(
		http.MethodPost,
		uploadURL,
		file,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create upload request: %w", err)
	}

	req.Header.Set("apikey", secretKey)
	req.Header.Set("Authorization", "Bearer "+secretKey)
	req.Header.Set("Content-Type", contentType)

	// Execute upload request
	client := &http.Client{
		Timeout: 2 * time.Minute,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("supabase upload failed: %w", err)
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(
			io.LimitReader(resp.Body, 4096),
		)

		return "", fmt.Errorf(
			"supabase upload failed: status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	// Generate public file URL
	fileURL := fmt.Sprintf(
		"%s/storage/v1/object/public/%s/%s",
		supabaseURL,
		url.PathEscape(bucket),
		escapedPath,
	)

	fmt.Println("File uploaded successfully:", filePath)

	return fileURL, nil
}
func GetFloat64Val(f *float64) float64 {
	if f != nil {
		return *f
	}
	return 0
}

func GetStringPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func GetFloatPointer(f float64) *float64 {
	if f == 0 {
		return nil
	}
	return &f
}

func RedeemClaims(tokenString string) (*CustomClaims, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("error loading configuration: %w", err)
	}

	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			// fmt.Println("\nJWTSECRET :", cfg.JWTSECRET)
			return []byte(cfg.JwtSecret), nil
		},
	)

	if err != nil || !token.Valid {
		log.Println("Not a valid token")
		return nil, errors.New("not a valid token")
	}
	// log.Println("\ntocken claims :", token.Claims)
	claims, ok := token.Claims.(*CustomClaims)

	if !ok {
		log.Println("Can't parse the claims")
		return nil, errors.New("can't parse the claims")
	}

	// userId := claims.Id
	// log.Println("userId", userId)

	return claims, nil
}

// Haversine formula to calculate distance between two points (in kilometers)
func HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth's radius in kilometers
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func GeneratePassword(name string) string {
	// Split the name by spaces and take the first word
	firstWord := strings.Split(strings.TrimSpace(name), " ")[0]
	return firstWord + "@123"
}

// Helper function to handle optional file uploads
func HandleOptionalFileUpload(r *http.Request, fieldName string) (string, error) {

	file, handler, err := r.FormFile(fieldName)

	if err != nil {
		if err == http.ErrMissingFile {
			return "", nil
		}

		return "", fmt.Errorf("failed to get uploaded file: %w", err)
	}

	defer file.Close()

	// Upload file to Supabase Storage
	fileURL, err := UploadFileInSpace(file, handler)
	if err != nil {
		return "", err
	}

	return fileURL, nil
}
