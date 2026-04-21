package model

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/liu599/FileServer/src/setting"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	db         *gorm.DB
	dbInitOnce sync.Once
	dbInitErr  error
)

func InitMySQL() error {
	dbInitOnce.Do(func() {
		dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8&parseTime=True&loc=Local",
			setting.DBUser,
			setting.DBPassword,
			setting.DBHost,
			setting.DBName,
		)
		db, dbInitErr = gorm.Open(mysql.Open(dsn), &gorm.Config{
			NamingStrategy: schema.NamingStrategy{
				SingularTable: true,
			},
		})
		if dbInitErr != nil {
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			dbInitErr = err
			return
		}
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
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
