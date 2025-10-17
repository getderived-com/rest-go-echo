package utils

import (
	"backend/internal/config"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Claims struct {
	UserID                  int32       `json:"userId"`
	Email                   string      `json:"email"`
	OrganisationID          pgtype.Int4 `json:"organizationId"`
	Username                string      `json:"username"`
	AssociatedToExternalOrg bool        `json:"associatedToExternalOrg"`
	jwt.RegisteredClaims
}

func getJWTExpiryTime() time.Duration {
	// default expiry time is 30 days
	expiryTimeInDaysStr := config.GetEnv("JWT_EXPIRY_TIME_IN_DAYS", "30")
	expiryTimeInDays, err := strconv.Atoi(expiryTimeInDaysStr)
	if err != nil {
		return 0
	}
	return time.Duration(expiryTimeInDays) * 24 * time.Hour
}

func GenerateJWT(args Claims) (string, error) {
	claims := Claims{
		UserID:                  args.UserID,
		Email:                   args.Email,
		OrganisationID:          args.OrganisationID,
		Username:                args.Username,
		AssociatedToExternalOrg: args.AssociatedToExternalOrg,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(getJWTExpiryTime())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.GetEnv("JWT_SECRET", "")))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %v", err)
	}

	return tokenString, nil
}

func ParseToken(user interface{}) *Claims {
	return user.(*jwt.Token).Claims.(*Claims)
}

// parse token from string
func ParseTokenFromString(token string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.GetEnv("JWT_SECRET", "")), nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
