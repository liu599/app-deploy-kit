package store

import (
	"errors"

	"gorm.io/gorm"
)

func ListTemplates() ([]Template, error) {
	db, err := GetSQLite()
	if err != nil {
		return nil, err
	}

	var templates []Template
	err = db.Order("id desc").Find(&templates).Error
	return templates, err
}

func GetTemplateByID(id uint64) (Template, error) {
	db, err := GetSQLite()
	if err != nil {
		return Template{}, err
	}

	var template Template
	err = db.First(&template, id).Error
	return template, err
}

func CreateTemplate(template *Template) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Create(template).Error
}

func UpdateTemplate(id uint64, updates map[string]interface{}) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Model(&Template{}).Where("id = ?", id).Updates(updates).Error
}

func DeleteTemplate(id uint64) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}

	var count int64
	if err := db.Model(&Task{}).Where("template_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("template has tasks and cannot be deleted")
	}
	return db.Delete(&Template{}, id).Error
}

func ListTasks() ([]Task, error) {
	db, err := GetSQLite()
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = db.Preload("Template").Order("id desc").Find(&tasks).Error
	return tasks, err
}

func GetTaskByID(id uint64) (Task, error) {
	db, err := GetSQLite()
	if err != nil {
		return Task{}, err
	}

	var task Task
	err = db.Preload("Template").First(&task, id).Error
	return task, err
}

func CreateTask(task *Task) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Create(task).Error
}

func UpdateTask(id uint64, updates map[string]interface{}) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Model(&Task{}).Where("id = ?", id).Updates(updates).Error
}

func DeleteTask(id uint64) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}

	var count int64
	if err := db.Model(&Execution{}).Where("task_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("task has executions and cannot be deleted")
	}
	return db.Delete(&Task{}, id).Error
}

func CreateExecution(execution *Execution) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Create(execution).Error
}

func UpdateExecution(id uint64, updates map[string]interface{}) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Model(&Execution{}).Where("id = ?", id).Updates(updates).Error
}

func ListExecutions(taskID uint64) ([]Execution, error) {
	db, err := GetSQLite()
	if err != nil {
		return nil, err
	}

	query := db.Preload("Task").Preload("Task.Template").Order("id desc")
	if taskID != 0 {
		query = query.Where("task_id = ?", taskID)
	}

	var executions []Execution
	err = query.Find(&executions).Error
	return executions, err
}

func GetExecutionByID(id uint64) (Execution, error) {
	db, err := GetSQLite()
	if err != nil {
		return Execution{}, err
	}

	var execution Execution
	err = db.Preload("Task").Preload("Task.Template").First(&execution, id).Error
	return execution, err
}

func DeleteExecution(id uint64) error {
	db, err := GetSQLite()
	if err != nil {
		return err
	}
	return db.Delete(&Execution{}, id).Error
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
