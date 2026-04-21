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
	"gopkg.in/mgo.v2/bson"
)

func CreateUser(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	mail := c.PostForm("email")
	fmt.Println(username, password, mail)
	if username != "" && password != "" && mail != "" {
		model.CreateUser(data.User{
			Userid:    bson.NewObjectId().Hex(),
			Name:      username,
			Password:  common.GeneratePwd(password + setting.AimiSecret),
			Mail:      mail,
			CreatedAt: int(time.Now().Unix()),
			LoggedAt:  int(time.Now().Unix()),
		})
	} else {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    "error",
			Message: e.GetMsg(e.INVALID_PARAMS),
		})
	}
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"success": "ok",
	})
}

func DeleteUser(c *gin.Context) {
	uid := c.PostForm("userid")
	model.DeleteUser(data.User{
		Userid: uid,
	})
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"success": "ok",
	})
}
