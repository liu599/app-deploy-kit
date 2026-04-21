package controller

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/ops/store"
)

type templatePayload struct {
	ID      uint64 `json:"id" form:"id"`
	Name    string `json:"name" form:"name" binding:"required"`
	Type    string `json:"type" form:"type" binding:"required"`
	Content string `json:"content" form:"content" binding:"required"`
}

type templateIDPayload struct {
	ID uint64 `json:"id" form:"id" binding:"required"`
}

func CreateTemplate(c *gin.Context) {
	var payload templatePayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if err := validateJSON(payload.Content); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	template := store.Template{
		Name:    strings.TrimSpace(payload.Name),
		Type:    strings.TrimSpace(payload.Type),
		Content: payload.Content,
	}
	if err := store.CreateTemplate(&template); err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}

	respondOpsOK(c, map[string]interface{}{"template": template})
}

func UpdateTemplate(c *gin.Context) {
	var payload templatePayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if payload.ID == 0 {
		respondOpsError(c, http.StatusBadRequest, errRequired("id"))
		return
	}
	if err := validateJSON(payload.Content); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}

	err := store.UpdateTemplate(payload.ID, map[string]interface{}{
		"name":    strings.TrimSpace(payload.Name),
		"type":    strings.TrimSpace(payload.Type),
		"content": payload.Content,
	})
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}

	template, err := store.GetTemplateByID(payload.ID)
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"template": template})
}

func DeleteTemplate(c *gin.Context) {
	var payload templateIDPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	if err := store.DeleteTemplate(payload.ID); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"deleted": true, "id": payload.ID})
}

func GetTemplates(c *gin.Context) {
	templates, err := store.ListTemplates()
	if err != nil {
		respondOpsError(c, http.StatusInternalServerError, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"templates": templates})
}

func GetTemplate(c *gin.Context) {
	var payload templateIDPayload
	if err := c.ShouldBind(&payload); err != nil {
		respondOpsError(c, http.StatusBadRequest, err)
		return
	}
	template, err := store.GetTemplateByID(payload.ID)
	if err != nil {
		status := http.StatusInternalServerError
		if store.IsNotFound(err) {
			status = http.StatusNotFound
		}
		respondOpsError(c, status, err)
		return
	}
	respondOpsOK(c, map[string]interface{}{"template": template})
}

func validateJSON(raw string) error {
	var payload interface{}
	return json.Unmarshal([]byte(raw), &payload)
}
