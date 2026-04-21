package middleware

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

func VerifyToken(maps interface{}) string {
	var flag string
	if !model.VerifyAuth(maps) {
		flag = e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL)
	} else if int(time.Now().Unix())-model.GetAuth(maps).Logged > setting.JwtTimeoutMinute*60 {
		flag = e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_TIMEOUT)
	}
	fmt.Println(flag)
	return flag
}

func contains(array []string, val string) bool {
	for i := 0; i < len(array); i++ {
		if array[i] == val {
			return true
		}
	}
	return false
}

var Whitelist = []string{
	"/token.get",
	"/files",
	"/nhfiles",
	"/filelist",
	"/nekofile",
	"/token.auth",
	"/ecs-music-create",
	"/ecs-music",
	"/tag.filelist",
	"/filelist.tag",
	"/aiminfile.thumb",
}

func TokenAuthMiddleware(c *gin.Context) {
	fmt.Println(c.Request.RequestURI)
	if c.Request.Method == "GET" || contains(Whitelist, c.Request.RequestURI) {
		c.Next()
		return
	}

	uid := c.Request.FormValue("uid")
	token := c.Request.FormValue("token")
	if uid == "" || token == "" {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    "请求格式错误",
			Message: e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
		})
		return
	}

	maps := map[string]interface{}{
		"uid":   uid,
		"token": token,
	}
	fmt.Println(maps)

	if flag := VerifyToken(maps); flag != "" {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    flag,
			Message: e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
		})
		return
	}

	c.Next()
}
