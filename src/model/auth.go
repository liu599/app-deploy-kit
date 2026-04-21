package model

import (
	"github.com/liu599/FileServer/src/data"
)

func GetAuth(maps interface{}) (authUserData data.Auth) {
	db.Where(maps).Find(&authUserData)
	return
}

func VerifyAuth(maps interface{}) bool {
	var count int64
	db.Model(&data.Auth{}).Where(maps).Count(&count)
	return count > 0
}

func ExistAuth(uid string) bool {
	return VerifyAuth(map[string]interface{}{
		"uid": uid,
	})
}

func CreateAuth(authUserData data.Auth) {
	db.Create(&data.Auth{
		Token:  authUserData.Token,
		Uid:    authUserData.Uid,
		Logged: authUserData.Logged,
	})
}

func UpdateAuth(authUserData data.Auth) {
	db.Where("uid = ?", authUserData.Uid).Updates(data.Auth{
		Token:  authUserData.Token,
		Logged: authUserData.Logged,
	})
}
