package database

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"log"
	"t.go/model"
)

var DB *gorm.DB

func InitDB() {
	db, err := gorm.Open(sqlite.Open("taxi_v1.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	DB = db
	autoMigrate()
}

func autoMigrate() {
	err := DB.AutoMigrate(
		&model.User{},
		&model.Car{},
		&model.Ads{},
	)
	if err != nil {
		log.Fatal(err)
	}
}
