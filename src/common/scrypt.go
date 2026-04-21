package common

import (
	"encoding/base64"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/liu599/FileServer/src/setting"
	"golang.org/x/crypto/scrypt"
)

func GeneratePwd(password string) (pwd string) {
	dk, _ := scrypt.Key([]byte(password), []byte(setting.JwtSecret), 16384, 8, 1, 32)
	pwd = base64.StdEncoding.EncodeToString(dk)
	return
}

func GenerateToken(username string, environmentVariable string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
	})
	tokenString, _ := token.SignedString([]byte(username + environmentVariable))

	return tokenString
}
