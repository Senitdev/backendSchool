package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Clé secrète de signature (à mettre idéalement dans ton fichier .env)
var jwtSecretKey = []byte("ton_secret_jwt_ultra_securise_pour_le_senegal2026@1")

type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	Email    string `json:"email"`
	TenantID string `json:"tenant_id"` // Crucial pour que Next.js sache quel schéma attaquer
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken crée un jeton JWT valide pour 24 heures
func GenerateToken(userID uint, email string, tenantID string, role string) (string, error) {
	claims := CustomClaims{
		UserID:   userID,
		Email:    email,
		TenantID: tenantID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecretKey)
}

// ValidateToken valide le JWT et retourne ses revendications (claims)
func ValidateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}
