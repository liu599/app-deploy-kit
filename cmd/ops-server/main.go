package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/bootstrap"
	"github.com/liu599/FileServer/src/ops/service"
	"github.com/liu599/FileServer/src/ops/store"
	"github.com/liu599/FileServer/src/setting"
)

func main() {
	setting.MustInitForOps()
	gin.SetMode(setting.RunMode)
	store.MustInitSQLite()
	defer store.CloseSQLite()
	if err := service.StartScheduler(); err != nil {
		log.Fatal(err)
	}

	engine := bootstrap.NewBaseEngine()
	bootstrap.RegisterOpsRoutes(engine)

	log.Fatal(engine.Run(setting.OpsHTTPPort))
}
