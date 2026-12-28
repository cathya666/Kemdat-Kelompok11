package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword mengubah password menjadi bcrypt hash.
func HashPassword(password string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )

    if err != nil {
        return "", err
    }

    return string(hash), nil
}

// CheckPassword memverifikasi password dengan hash.
func CheckPassword(password, hash string) bool {
    if hash == "" {
        return false
    }

    err := bcrypt.CompareHashAndPassword(
        []byte(hash),
        []byte(password),
    )

    return err == nil
}