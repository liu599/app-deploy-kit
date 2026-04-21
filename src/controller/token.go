package controller

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/e"
	"github.com/liu599/FileServer/src/model"
	"github.com/liu599/FileServer/src/setting"
)

func GetToken(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	fmt.Println(setting.AimiSecret, setting.JwtSecret)
	if username == "" || password == "" {
		common.RespondError(c, e.INVALID_PARAMS, data.Error{
			Message: "lost user name or password",
		})
		return
	}

	maps := map[string]interface{}{
		"name":     username,
		"password": common.GeneratePwd(password + setting.AimiSecret),
	}
	fmt.Println(maps)

	user := model.GetUser(maps)
	fmt.Println(user)
	if user.UID <= 0 {
		common.RespondError(c, e.INVALID_PARAMS, data.Error{
			Message: "Invalid username or password",
		})
		return
	}

	auth := data.Auth{
		Token:  common.GenerateToken(user.Name, setting.JwtSecret),
		Uid:    user.Userid,
		Logged: int(time.Now().Unix()),
	}
	if model.ExistAuth(user.Userid) {
		fmt.Println("Update")
		model.UpdateAuth(auth)
	} else {
		fmt.Println("Create")
		model.CreateAuth(auth)
	}
	common.Respond(c, e.SUCCESS, map[string]interface{}{
		"token": auth.Token,
		"uid":   auth.Uid,
	})
}

func AuthorizeToken(c *gin.Context) {
	userId := c.PostForm("uid")
	token := c.PostForm("token")

	if userId == "" || token == "" {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Message: e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
		})
		return
	}

	maps := map[string]interface{}{
		"uid":   userId,
		"token": token,
	}
	fmt.Println(maps)

	if !model.VerifyAuth(maps) {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Message: e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
		})
		return
	}

	if int(time.Now().Unix())-model.GetAuth(maps).Logged > setting.JwtTimeoutMinute*60 {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Message: e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_TIMEOUT),
		})
		return
	}
	common.Respond(c, e.SUCCESS)
}
