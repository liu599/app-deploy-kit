package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/ops/store"
)

func GetExecutions(c *gin.Context) {
	taskID, _ := strconv.ParseUint(c.Query("task_id"), 10, 64)
	executions, err := store.ListExecutions(taskID)
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"executions": executions})
}

func GetExecution(c *gin.Context) {
	var payload struct {
		ID uint64 `json:"id" form:"id" binding:"required"`
	}
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	execution, err := store.GetExecutionByID(payload.ID)
	if err != nil {
		status := http.StatusInternalServerError
		if store.IsNotFound(err) {
			status = http.StatusNotFound
		}
		respondOpsError(c, status, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"execution": execution})
}

func DeleteExecution(c *gin.Context) {
	var payload struct {
		ID uint64 `json:"id" form:"id" binding:"required"`
	}
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	if err := store.DeleteExecution(payload.ID); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"deleted": true, "id": payload.ID})
}
