package bootstrap

import (
	"github.com/gin-gonic/gin"
	opscontroller "github.com/liu599/FileServer/src/ops/controller"
)

func RegisterOpsRoutes(engine *gin.Engine) {
	engine.GET("/healthz", opscontroller.Healthz)
	engine.GET("/ops/healthz", opscontroller.Healthz)

	engine.POST("/template.create", opscontroller.CreateTemplate)
	engine.POST("/template.update", opscontroller.UpdateTemplate)
	engine.POST("/template.delete", opscontroller.DeleteTemplate)
	engine.GET("/templates.get", opscontroller.GetTemplates)
	engine.POST("/template.get", opscontroller.GetTemplate)

	engine.POST("/task.create", opscontroller.CreateTask)
	engine.POST("/task.update", opscontroller.UpdateTask)
	engine.POST("/task.delete", opscontroller.DeleteTask)
	engine.GET("/tasks.get", opscontroller.GetTasks)
	engine.POST("/task.get", opscontroller.GetTask)
	engine.POST("/task.trigger", opscontroller.TriggerTask)
	engine.POST("/task.enable", opscontroller.EnableTask)
	engine.POST("/task.disable", opscontroller.DisableTask)

	engine.GET("/executions.get", opscontroller.GetExecutions)
	engine.POST("/execution.get", opscontroller.GetExecution)
	engine.POST("/execution.delete", opscontroller.DeleteExecution)
}
