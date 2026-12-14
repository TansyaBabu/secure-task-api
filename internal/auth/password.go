// Package auth hashes passwords and issues and checks access tokens.
package auth

import "golang.org/x/crypto/bcrypt"

// BcryptHasher stores passwords as salted bcrypt hashes.
type BcryptHasher struct{ Cost int }

func (h BcryptHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.Cost)
	return string(hash), err
}

func (h BcryptHasher) Matches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
