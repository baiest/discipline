package infrastructure

import "golang.org/x/crypto/bcrypt"

const bcryptCost = 12

// bcryptHasher implements PasswordHasher using bcrypt.
type bcryptHasher struct{}

// NewBcryptHasher creates a new bcrypt-based PasswordHasher.
func NewBcryptHasher() PasswordHasher {
	return &bcryptHasher{}
}

func (h *bcryptHasher) Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (h *bcryptHasher) Verify(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
