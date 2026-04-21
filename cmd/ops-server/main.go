package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/bootstrap"
	"github.com/liu599/FileServer/src/setting"
)

func main() {
	gin.SetMode(setting.RunMode)

	engine := bootstrap.NewBaseEngine()
	bootstrap.RegisterOpsRoutes(engine)

	log.Fatal(engine.Run(setting.OpsHTTPPort))
}
