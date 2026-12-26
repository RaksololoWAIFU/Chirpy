package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	check_header := headers.Get("Authorization")
	if check_header == "" {
		return "", errors.New("Theres is no header called Authorization")
	}
	token, ok := strings.CutPrefix(check_header, "Bearer ")
	if !ok {
		return "", errors.New("Couldnt cut prefix")
	}
	return strings.TrimSpace(token), nil

}
