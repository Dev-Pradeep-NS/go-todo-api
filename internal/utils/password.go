package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword returns a bcrypt hash suitable for storing in the users table.
func HashPassword(password string) (string, error) {
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPass), nil
}

// ValidatePassword reports whether pass matches the stored bcrypt hash.
func ValidatePassword(hashPass []byte, pass []byte) bool {
	if err := bcrypt.CompareHashAndPassword(hashPass, pass); err != nil {
		return false
	}
	return true
}
