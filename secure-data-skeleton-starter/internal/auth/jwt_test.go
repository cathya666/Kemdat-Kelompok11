package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"onprem_release/internal/model"

	"github.com/golang-jwt/jwt/v5"
)

func setupKeys(t *testing.T) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	priv := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	privPath, pubPath := filepath.Join(dir, "private.pem"), filepath.Join(dir, "public.pem")
	if err := os.WriteFile(privPath, priv, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubPath, pub, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := LoadKeys(privPath, pubPath); err != nil {
		t.Fatalf("LoadKeys: %v", err)
	}
}

var testUser = &model.User{ID: 7, Username: "analyst", Role: "analyst"}

func b64(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

func TestGenerateAndValidateToken(t *testing.T) {
	setupKeys(t)
	tok, err := GenerateToken(testUser, time.Minute)
	if err != nil || strings.Count(tok, ".") != 2 {
		t.Fatalf("GenerateToken = %q, %v: want a token with three parts", tok, err)
	}
	claims, err := ValidateToken(tok)
	if err != nil {
		t.Fatalf("a fresh token must be valid: %v", err)
	}
	if claims.UserID != 7 || claims.Username != "analyst" || claims.Role != "analyst" {
		t.Errorf("claims do not match the user: %+v", claims)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		t.Error("the token must have exp and iat")
	}
}

func TestValidateRejectsTamperedPayload(t *testing.T) {
	setupKeys(t)
	tok, err := GenerateToken(testUser, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(tok, ".")
	forgedPayload := b64(`{"user_id":7,"username":"analyst","role":"admin","exp":4102444800}`)
	if _, err := ValidateToken(parts[0] + "." + forgedPayload + "." + parts[2]); err == nil {
		t.Error("a token whose payload was changed must be rejected")
	}
}

func TestValidateRejectsExpiredToken(t *testing.T) {
	setupKeys(t)
	tok, err := GenerateToken(testUser, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateToken(tok); err == nil {
		t.Error("an expired token must be rejected")
	}
}

func TestValidateRejectsAlgNone(t *testing.T) {
	setupKeys(t)
	none := b64(`{"alg":"none","typ":"JWT"}`) + "." + b64(`{"user_id":1,"username":"admin","role":"admin","exp":4102444800}`) + "."
	if _, err := ValidateToken(none); err == nil {
		t.Error("a token with alg=none must be rejected")
	}
}

func TestValidateRejectsGarbage(t *testing.T) {
	setupKeys(t)
	for _, s := range []string{"", "abc", "abc.def", "a.b.c"} {
		if _, err := ValidateToken(s); err == nil {
			t.Errorf("%q must be rejected", s)
		}
	}
}

func TestValidateRejectsTokenSignedWithAnotherKey(t *testing.T) {
	setupKeys(t)
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	claims := Claims{UserID: 1, Username: "admin", Role: "admin", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(other)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateToken(tok); err == nil {
		t.Error("a token signed with a different key must be rejected")
	}
}
