package auth

import (
	"strings"
	"testing"
)

func TestJWTSecretKeyMustBeConfigured(t *testing.T) {
	for _, secret := range []string{"", "too-short"} {
		t.Run(secret, func(t *testing.T) {
			t.Setenv("JWT_SECRET_KEY", secret)

			if err := ValidateConfig(); err == nil {
				t.Fatal("ValidateConfig() succeeded without a sufficiently long key")
			}
			if _, err := GenerateToken("1"); err == nil {
				t.Fatal("GenerateToken() succeeded without a sufficiently long key")
			}
			if _, err := ValidateToken("token"); err == nil {
				t.Fatal("ValidateToken() succeeded without a sufficiently long key")
			}
		})
	}
}

func TestJWTTokenRoundTrip(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", strings.Repeat("a", minimumSecretKeyLength))

	token, err := GenerateToken("42")
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}
	if claims.Issuer != "42" {
		t.Fatalf("token issuer = %q, want %q", claims.Issuer, "42")
	}
}
