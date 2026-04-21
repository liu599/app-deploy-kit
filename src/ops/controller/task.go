package controller

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/ops/service"
	"github.com/liu599/FileServer/src/ops/store"
	"github.com/robfig/cron/v3"
)

type taskPayload struct {
	ID             uint64 `json:"id" form:"id"`
	TemplateID     uint64 `json:"template_id" form:"template_id" binding:"required"`
	CronExpr       string `json:"cron_expr" form:"cron_expr"`
	IsActive       *bool  `json:"is_active" form:"is_active"`
	ParamsOverride string `json:"params_override" form:"params_override"`
	TriggerMode    string `json:"trigger_mode" form:"trigger_mode" binding:"required"`
}

type taskIDPayload struct {
	ID uint64 `json:"id" form:"id" binding:"required"`
}

type taskTriggerPayload struct {
	ID            uint64 `json:"id" form:"id" binding:"required"`
	TriggerSource string `json:"trigger_source" form:"trigger_source"`
}

func CreateTask(c *gin.Context) {
	var payload taskPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if err := validateTaskPayload(payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	task := store.Task{
		TemplateID:     payload.TemplateID,
		CronExpr:       strings.TrimSpace(payload.CronExpr),
		IsActive:       isActive,
		ParamsOverride: payload.ParamsOverride,
		TriggerMode:    strings.TrimSpace(payload.TriggerMode),
	}
	if err := store.CreateTask(&task); err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}

	created, err := store.GetTaskByID(task.ID)
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"task": created})
}

func UpdateTask(c *gin.Context) {
	var payload taskPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if payload.ID == 0 {
		respondOpsError(c, http.StatusBadRequest, errRequired("id"))
		return
	}
	if err := validateTaskPayload(payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	err := store.UpdateTask(payload.ID, map[string]interface{}{
		"template_id":     payload.TemplateID,
		"cron_expr":       strings.TrimSpace(payload.CronExpr),
		"is_active":       isActive,
		"params_override": payload.ParamsOverride,
		"trigger_mode":    strings.TrimSpace(payload.TriggerMode),
	})
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}

	task, err := store.GetTaskByID(payload.ID)
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"task": task})
}

func DeleteTask(c *gin.Context) {
	var payload taskIDPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if err := store.DeleteTask(payload.ID); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"deleted": true, "id": payload.ID})
}

func GetTasks(c *gin.Context) {
	tasks, err := store.ListTasks()
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"tasks": tasks})
}

func GetTask(c *gin.Context) {
	var payload taskIDPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	task, err := store.GetTaskByID(payload.ID)
	if err != nil {
		status := http.StatusInternalServerError
		if store.IsNotFound(err) {
			status = http.StatusNotFound
		}
		respondOpsError(c, status, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"task": task})
}

func TriggerTask(c *gin.Context) {
	var payload taskTriggerPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	triggerSource := strings.TrimSpace(payload.TriggerSource)
	if triggerSource == "" {
		triggerSource = "manual"
	}

	execution, err := service.TriggerTask(payload.ID, triggerSource)
	if err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"execution": execution})
}

func EnableTask(c *gin.Context) {
	setTaskActive(c, true)
}

func DisableTask(c *gin.Context) {
	setTaskActive(c, false)
}

func setTaskActive(c *gin.Context, active bool) {
	var payload taskIDPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if err := store.UpdateTask(payload.ID, map[string]interface{}{"is_active": active}); err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}

	task, err := store.GetTaskByID(payload.ID)
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"task": task})
}

func validateTaskPayload(payload taskPayload) error {
	if payload.TemplateID == 0 {
		return errRequired("template_id")
	}
	if _, err := store.GetTemplateByID(payload.TemplateID); err != nil {
		return err
	}
	if payload.ParamsOverride != "" {
		if err := validateJSON(payload.ParamsOverride); err != nil {
			return err
		}
	}

	mode := strings.TrimSpace(payload.TriggerMode)
	switch mode {
	case "manual", "cron", "once":
	default:
		return errRequired("trigger_mode must be one of manual/cron/once")
	}
	if mode == "cron" {
		if strings.TrimSpace(payload.CronExpr) == "" {
			return errRequired("cron_expr is required when trigger_mode=cron")
		}
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		if _, err := parser.Parse(strings.TrimSpace(payload.CronExpr)); err != nil {
			return err
		}
	}
	return nil
}

func errRequired(message string) error {
	return errors.New(message)
}
