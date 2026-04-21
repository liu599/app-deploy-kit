package model

import (
	"testing"
	"time"

	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/setting"
	"github.com/stretchr/testify/assert"
	"gopkg.in/mgo.v2/bson"
)

const (
	username = "test"
	password = "test"
	mail     = "example@example.com"
)

func TestUser(t *testing.T) {
	requireLegacyMySQLTests(t)
	// Create User
	createUser()

	// Get Created User
	usr := getUser()
	assert.Equal(t, mail, usr.Mail)

	// Delete User
	DeleteUser(usr)
	assert.Equal(t, 0, getUser().UID)
}

func createUser() {
	CreateUser(data.User{
		Userid:    bson.NewObjectId().Hex(),
		Name:      username,
		Password:  common.GeneratePwd(password + setting.AimiSecret),
		Mail:      mail,
		CreatedAt: int(time.Now().Unix()),
		LoggedAt:  int(time.Now().Unix()),
	})
}

func getUser() data.User {
	return GetUser(map[string]interface{}{
		"name":     username,
		"password": common.GeneratePwd(password + setting.AimiSecret),
	})
}

func deleteUser() {
	DeleteUser(getUser())
}
