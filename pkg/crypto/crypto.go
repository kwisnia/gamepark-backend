package crypto

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	config_loader "github.com/kwisnia/inzynierka-backend/internal/pkg/config"
	"golang.org/x/crypto/bcrypt"
	"log"
	"strings"
	"time"
)

const tokenDuration = time.Hour * 24 * 30

type JwtClaims struct {
	jwt.RegisteredClaims
	Username string
	UserID   uint
}

func HashAndSalt(pwd string) string {
	bytePwd := []byte(pwd)
	hash, err := bcrypt.GenerateFromPassword(bytePwd, bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
	}
	return string(hash)
}

func ComparePasswords(hashedPwd string, plainPwd string) bool {
	byteHash := []byte(hashedPwd)
	bytePwd := []byte(plainPwd)
	err := bcrypt.CompareHashAndPassword(byteHash, bytePwd)
	return err == nil
}

func CreateToken(username string, userID uint) (string, error) {
	secret := config_loader.GetEnv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT_SECRET is not set")
	}
	now := time.Now()
	accessTokenClaims := JwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenDuration)),
		},
		Username: username,
		UserID:   userID,
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS512, accessTokenClaims)
	token, err := accessToken.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return token, nil
}

func ValidateToken(tokenString string) (*string, *uint, bool) {
	secret := config_loader.GetEnv("JWT_SECRET")
	if secret == "" || !strings.HasPrefix(tokenString, "Bearer ") {
		return nil, nil, false
	}
	jwtString := strings.TrimPrefix(tokenString, "Bearer ")
	token, err := jwt.ParseWithClaims(
		jwtString,
		&JwtClaims{},
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS512.Alg()}),
	)
	if err != nil || !token.Valid {
		return nil, nil, false
	}
	claims, ok := token.Claims.(*JwtClaims)
	if !ok {
		return nil, nil, false
	}
	return &claims.Username, &claims.UserID, true
}
