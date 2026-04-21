package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/liu599/FileServer/src/ops/store"
	"github.com/liu599/FileServer/src/setting"
)

type templateContent struct {
	Project       string                 `json:"project"`
	Steps         []templateStep         `json:"steps"`
	DefaultParams map[string]interface{} `json:"default_params"`
}

type templateStep struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Command string `json:"command"`
}

func TriggerTask(taskID uint64, triggerSource string) (store.Execution, error) {
	task, err := store.GetTaskByID(taskID)
	if err != nil {
		return store.Execution{}, err
	}
	if !task.IsActive {
		return store.Execution{}, errors.New("task is disabled")
	}

	logDir := filepath.Join(setting.OpsSQLiteLogRoot, fmt.Sprintf("%d", task.ID))
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return store.Execution{}, err
	}

	execution := store.Execution{
		TaskID:        task.ID,
		Status:        store.ExecutionStatusRunning,
		StartAt:       time.Now(),
		TriggerSource: triggerSource,
	}
	if err := store.CreateExecution(&execution); err != nil {
		return store.Execution{}, err
	}

	execution.LogPath = filepath.Join(logDir, fmt.Sprintf("%d.log", execution.ID))
	if err := store.UpdateExecution(execution.ID, map[string]interface{}{
		"log_path": execution.LogPath,
	}); err != nil {
		return execution, err
	}

	go runExecution(task, execution)

	return execution, nil
}

func runExecution(task store.Task, execution store.Execution) {
	now := time.Now()
	_ = store.UpdateTask(task.ID, map[string]interface{}{
		"last_triggered_at": &now,
	})

	endAt := time.Now()
	finalStatus := store.ExecutionStatusDone
	errorMessage := ""
	snapshotPath := ""

	if err := os.MkdirAll(filepath.Dir(execution.LogPath), 0o755); err != nil {
		finalStatus = store.ExecutionStatusFail
		errorMessage = err.Error()
		_ = store.UpdateExecution(execution.ID, map[string]interface{}{
			"status":        finalStatus,
			"error_message": errorMessage,
			"end_at":        &endAt,
		})
		return
	}

	logFile, err := os.OpenFile(execution.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		finalStatus = store.ExecutionStatusFail
		errorMessage = err.Error()
		_ = store.UpdateExecution(execution.ID, map[string]interface{}{
			"status":        finalStatus,
			"error_message": errorMessage,
			"end_at":        &endAt,
		})
		return
	}
	defer logFile.Close()

	content, params, err := buildExecutionSnapshot(task)
	if err != nil {
		finalStatus = store.ExecutionStatusFail
		errorMessage = err.Error()
	} else {
		snapshotPath, err = writeSnapshot(execution.ID, task.ID, params)
		if err != nil {
			finalStatus = store.ExecutionStatusFail
			errorMessage = err.Error()
		} else {
			if _, err := fmt.Fprintf(logFile, "[%s] task %d start\n", time.Now().Format(time.RFC3339), task.ID); err != nil {
				finalStatus = store.ExecutionStatusFail
				errorMessage = err.Error()
			} else {
				err = runTemplateSteps(logFile, content.Steps)
				if err != nil {
					finalStatus = store.ExecutionStatusFail
					errorMessage = err.Error()
				}
			}
		}
	}

	endAt = time.Now()
	_ = store.UpdateExecution(execution.ID, map[string]interface{}{
		"status":         finalStatus,
		"error_message":  errorMessage,
		"end_at":         &endAt,
		"snapshot":       snapshotPath,
		"log_path":       execution.LogPath,
		"trigger_source": execution.TriggerSource,
	})
}

func buildExecutionSnapshot(task store.Task) (templateContent, map[string]interface{}, error) {
	var content templateContent
	if err := json.Unmarshal([]byte(task.Template.Content), &content); err != nil {
		return templateContent{}, nil, fmt.Errorf("invalid template content: %w", err)
	}
	if len(content.Steps) == 0 {
		return templateContent{}, nil, errors.New("template has no steps")
	}

	params := map[string]interface{}{}
	for k, v := range content.DefaultParams {
		params[k] = v
	}

	if task.ParamsOverride != "" {
		var override map[string]interface{}
		if err := json.Unmarshal([]byte(task.ParamsOverride), &override); err != nil {
			return templateContent{}, nil, fmt.Errorf("invalid params_override: %w", err)
		}
		for k, v := range override {
			params[k] = v
		}
	}

	return content, params, nil
}

func writeSnapshot(executionID, taskID uint64, params map[string]interface{}) (string, error) {
	snapshotDir := filepath.Join(setting.OpsSQLiteLogRoot, fmt.Sprintf("%d", taskID))
	if err := os.MkdirAll(snapshotDir, 0o755); err != nil {
		return "", err
	}

	snapshotPath := filepath.Join(snapshotDir, fmt.Sprintf("%d.snapshot.json", executionID))
	content, err := json.MarshalIndent(map[string]interface{}{
		"task_id":      taskID,
		"execution_id": executionID,
		"params":       params,
	}, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(snapshotPath, content, 0o644); err != nil {
		return "", err
	}
	return snapshotPath, nil
}

func runTemplateSteps(logFile *os.File, steps []templateStep) error {
	for _, step := range steps {
		if step.Type != "shell" {
			return fmt.Errorf("unsupported step type: %s", step.Type)
		}
		if _, err := fmt.Fprintf(logFile, "[%s] step=%s command=%s\n", time.Now().Format(time.RFC3339), step.Name, step.Command); err != nil {
			return err
		}

		cmd := exec.CommandContext(context.Background(), "powershell", "-NoProfile", "-Command", step.Command)
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("step %s failed: %w", step.Name, err)
		}
	}
	return nil
}
