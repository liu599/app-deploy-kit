package common

import (
	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/data"
)

func Respond(context *gin.Context, code int, data ...map[string]interface{}) {
	res := gin.H{}

	for _, v := range data {
		for k, m := range v {
			switch t := m.(type) {
			default:
				res[k] = t
			}
		}
	}

	res["success"] = true
	res["code"] = 0

	Response(context, code, res)
	context.Abort()
}

func RespondError(context *gin.Context, code int, err data.Error) {
	Response(context, code, gin.H{
		"success": false,
		"error":   err,
		"code":    1,
	})
	context.Abort()
}

// Response
func Response(context *gin.Context, code int, data gin.H) {
	context.Header("Access-Control-Expose-Headers", "Access-Token, UUid, X-Real-Ip")
	context.Header("X-Real-Ip", context.ClientIP())
	// context.SetCookie("_nekohand_x3x", context.ClientIP(), 3600, "/", "blog.nekohand.moe", true, false)
	context.JSON(code, data)
}
