package model

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"github.com/liu599/FileServer/src/setting"
)

var (
	db         *gorm.DB
	dbInitOnce sync.Once
	dbInitErr  error
)

func InitMySQL() error {
	dbInitOnce.Do(func() {
		db, dbInitErr = gorm.Open(setting.DBType, fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8&parseTime=True&loc=Local",
			setting.DBUser,
			setting.DBPassword,
			setting.DBHost,
			setting.DBName))
		if dbInitErr != nil {
			return
		}

		gorm.DefaultTableNameHandler = func(db *gorm.DB, defaultTableName string) string {
			return defaultTableName
		}
		db.SingularTable(true)

		sqlDB := db.DB()
		sqlDB.SetMaxIdleConns(setting.MaxIdle)
		sqlDB.SetMaxOpenConns(setting.MaxOpen)
		sqlDB.SetConnMaxLifetime(time.Duration(setting.DBConnMaxLifetimeMinute) * time.Minute)
		sqlDB.SetConnMaxIdleTime(time.Duration(setting.DBConnMaxIdleTimeMinute) * time.Minute)

		dbInitErr = sqlDB.Ping()
	})

	return dbInitErr
}

func MustInitMySQL() {
	if err := InitMySQL(); err != nil {
		log.Panicln(err)
	}
}

func CloseMySQL() error {
	if db == nil {
		return nil
	}
	return db.DB().Close()
}
