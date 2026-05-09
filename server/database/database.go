package database

import (
	"log"
	"os"

	"github.com/wannawat/moviestreaming/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DBconn *gorm.DB

func ConnectDB() {
	// การให้ใช้ Key ใน Env
	user := os.Getenv("db_user")
	password := os.Getenv("db_password")
	dbname := os.Getenv("db_name")

	// ถ้าหากไม่ต้องใช้ ENV จะต้องเขียนแบบนี้
	// dsn := "root:wannawat@tcp(127.0.0.1:3306)/fiber_blog?charset=utf8mb4&parseTime=True&loc=Local"

	// ใช้ ENV
	dsn := user + ":" + password + "@tcp(127.0.0.1:3306)/" + dbname + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})

	if err != nil {
		panic("Database connection failed.")
	}
	DBconn = db

	db.AutoMigrate(new(model.Blog))

	log.Println("Connection Successfull")

}
