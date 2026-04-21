package store

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/liu599/FileServer/src/setting"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	opsDB     *gorm.DB
	opsDBOnce sync.Once
	opsDBErr  error
)

func InitSQLite() error {
	if !setting.OpsSQLiteEnabled {
		return nil
	}

	opsDBOnce.Do(func() {
		dbPath := filepath.Clean(setting.OpsSQLitePath)
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			opsDBErr = err
			return
		}

		opsDB, opsDBErr = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
			NamingStrategy: schema.NamingStrategy{
				SingularTable: true,
			},
		})
		if opsDBErr != nil {
			return
		}

		sqlDB, err := opsDB.DB()
		if err != nil {
			opsDBErr = err
			return
		}
		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(1)

		if setting.OpsSQLiteAutoMigrate {
			opsDBErr = opsDB.AutoMigrate(&Template{}, &Task{}, &Execution{})
		}
	})

	return opsDBErr
}

func MustInitSQLite() {
	if err := InitSQLite(); err != nil {
		panic(err)
	}
}

func GetSQLite() (*gorm.DB, error) {
	if !setting.OpsSQLiteEnabled {
		return nil, errors.New("ops sqlite is disabled")
	}
	if err := InitSQLite(); err != nil {
		return nil, err
	}
	return opsDB, nil
}

func CloseSQLite() error {
	if opsDB == nil {
		return nil
	}
	sqlDB, err := opsDB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
