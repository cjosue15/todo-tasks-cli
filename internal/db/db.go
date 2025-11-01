package db

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("./tasks.db"), &gorm.Config{})

	if err != nil {
		panic("failed to connect database")
	}

	return db
}
