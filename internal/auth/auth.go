package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	hashed_password, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("couldnt hash password %v", err)
	}
	return hashed_password, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	compared, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("couldnt compare passwords %v", err)
	}
	return compared, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	start := time.Now().UTC()
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(start),
		ExpiresAt: jwt.NewNumericDate(start.Add(expiresIn)),
		Subject:   userID.String(),
	}
	tokenerio := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	byteTokenSecret := []byte(tokenSecret)
	return tokenerio.SignedString(byteTokenSecret)

}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {

	byteTokenSecret := []byte(tokenSecret)

	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return byteTokenSecret, nil
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid token: %v", err)
	}
	subject, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid token: %v", err)
	}
	convert_uuid, err := uuid.Parse(subject)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Couldnt convert string to uuid: %v", err)
	}
	return convert_uuid, nil
}

func GetAPIKey(headers http.Header) (string, error) {
	check_header := headers.Get("Authorization")
	if check_header == "" {
		return "", errors.New("Theres is no header called Authorization")
	}
	apikey, ok := strings.CutPrefix(check_header, "ApiKey ")
	if !ok {
		return "", errors.New("Couldnt cut prefix")
	}
	return strings.TrimSpace(apikey), nil

}
