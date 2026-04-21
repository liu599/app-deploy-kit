package model

import "github.com/liu599/FileServer/src/data"

func GetUser(maps interface{}) (user data.User) {
	db.Where(maps).Find(&user)
	return
}

func CreateUser(userData data.User) {
	db.Create(&userData)
}

func DeleteUser(userData data.User) {
	db.Exec("DELETE from user where userid = ?", userData.Userid)
	db.Exec("DELETE from auth where uid = ?", userData.Userid)
}
