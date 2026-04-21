package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
)

func respondOpsError(c *gin.Context, status int, err error) {
	common.RespondError(c, status, data.Error{
		Code:    "ops_error",
		Message: err.Error(),
	})
}

func respondOpsOK(c *gin.Context, payload map[string]interface{}) {
	common.Respond(c, http.StatusOK, payload)
}
