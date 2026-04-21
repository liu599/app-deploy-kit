package bootstrap

import (
	"github.com/gin-gonic/gin"
	opscontroller "github.com/liu599/FileServer/src/ops/controller"
)

func RegisterOpsRoutes(engine *gin.Engine) {
	engine.GET("/healthz", opscontroller.Healthz)
	engine.GET("/ops/healthz", opscontroller.Healthz)
}
