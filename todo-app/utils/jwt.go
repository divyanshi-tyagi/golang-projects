package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims represents the data stored inside the JWT
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken creates a signed JWT token
func GenerateToken(userID uint, email, role, secret string, expireHours int) (string, error) {
	claims := JWTClaims{ //this struct will hold all payload information
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{ //handles standard attributes like expire time, issuer, issue time
			ExpiresAt: jwt.NewNumericDate( //timestamp when this token becomes invalid
				time.Now().Add(time.Duration(expireHours) * time.Hour),
			),
			IssuedAt: jwt.NewNumericDate(time.Now()), //wraps current system time
		},
	}

	//join hashing algo and entire claims data into the structural header and payload of JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken verifies the token and return the claims
func ValidateToken(tokenString, secret string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims( //splits token string into its 3 parts: header, payload, signature
		tokenString,
		&JWTClaims{}, //take JSON data found in token's payload and unmarshal/ convert from json to go struct
		func(token *jwt.Token) (interface{}, error) {

			//Verify signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok { //HMAC+SHA256 : most common signing method for rest API
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(secret), nil
		},
	)
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
