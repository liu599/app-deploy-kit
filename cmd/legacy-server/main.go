package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/bootstrap"
	"github.com/liu599/FileServer/src/model"
	"github.com/liu599/FileServer/src/setting"
)

func main() {
	setting.MustInitForLegacy()
	gin.SetMode(setting.RunMode)
	model.MustInitMySQL()
	defer model.CloseMySQL()

	engine := bootstrap.NewBaseEngine()
	bootstrap.RegisterLegacyRoutes(engine)

	log.Fatal(engine.Run(setting.HTTPPort))
}
