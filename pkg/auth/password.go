package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func CreateHashPassword(password string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("token generation: %w", err)
	}
	return hash, nil
}

func CheckPassword(input, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input)); if err != nil{
		return false
	}
	return true
}
