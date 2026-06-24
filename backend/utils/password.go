package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(raw string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(hashOrPlain, raw string) bool {
	if hashOrPlain == raw {
		return true
	}
	return bcrypt.CompareHashAndPassword([]byte(hashOrPlain), []byte(raw)) == nil
}
