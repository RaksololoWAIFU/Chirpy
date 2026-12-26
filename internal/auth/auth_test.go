package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "moj-super-tajny-klucz"

	token, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("nie udało się utworzyć JWT: %v", err)
	}

	gotID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("nieoczekiwany błąd podczas walidacji JWT: %v", err)
	}

	if gotID != userID {
		t.Errorf("oczekiwano userID %v, otrzymano %v", userID, gotID)
	}
}

func TestExpiredJWT(t *testing.T) {
	userID := uuid.New()
	secret := "moj-super-tajny-klucz"

	token, err := MakeJWT(userID, secret, -time.Hour)
	if err != nil {
		t.Fatalf("nie udało się utworzyć JWT: %v", err)
	}

	_, err = ValidateJWT(token, secret)
	if err == nil {
		t.Fatal("oczekiwano błędu dla wygasłego tokena, ale go nie było")
	}
}

func TestWrongSecretJWT(t *testing.T) {
	userID := uuid.New()
	secret := "moj-super-tajny-klucz"

	token, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("nie udało się utworzyć JWT: %v", err)
	}

	_, err = ValidateJWT(token, "zly-klucz")
	if err == nil {
		t.Fatal("oczekiwano błędu dla złego sekretu, ale go nie było")
	}
}
