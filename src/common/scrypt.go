package common

import (
	"encoding/base64"
	"github.com/dgrijalva/jwt-go"
	"github.com/liu599/FileServer/src/setting"
	"golang.org/x/crypto/scrypt"
	"time"
)

func GeneratePwd(password string) (pwd string) {
	dk, _ := scrypt.Key([]byte(password), []byte(setting.JwtSecret), 16384, 8, 1, 32)
	pwd = base64.StdEncoding.EncodeToString(dk)
	return
}

func GenerateToken(username string, environmentVariable string) string {

	token := jwt.New(jwt.SigningMethodHS256)
	claims := make(jwt.MapClaims)
	claims["exp"] = time.Now().Add(time.Hour * time.Duration(1)).Unix()
	claims["iat"] = time.Now().Unix()
	token.Claims = claims
	//fmt.Printf("\n%v\n", username + environmentVariable)
	tokenString, _ := token.SignedString([]byte(username + environmentVariable))

	return tokenString
}
