package model

import (
	"testing"
	"time"

	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/setting"
)

func TestExistAuth(t *testing.T) {
	requireLegacyMySQLTests(t)
	// Prepare
	createUser()
	defer deleteUser()

	usr := getUser()
	if ExistAuth(usr.Userid) {
		t.Error("Auth should not exist in new accounts.")
		return
	}

	CreateAuth(data.Auth{
		Token:  common.GenerateToken(usr.Name, setting.JwtSecret),
		Uid:    usr.Userid,
		Logged: int(time.Now().Unix()),
	})
	if !ExistAuth(usr.Userid) {
		t.Error("Unexpected auth not exist after CreateAuth.")
		return
	}
}
