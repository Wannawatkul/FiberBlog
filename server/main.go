package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/wannawat/moviestreaming/database"
	"github.com/wannawat/moviestreaming/router"
)

// เรียกการเชื่อมต่อของ database
func init() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	database.ConnectDB()

}
func main() {
	//หากมี error ในการต่อกับ database
	sqlDb, err := database.DBconn.DB()
	//ให้หยุดโปรแกรมแล้วแสดง error
	if err != nil {
		panic("Error in sql connection")
	}
	// เอาไว้ปิด DB
	defer sqlDb.Close()
	//start server ของ fiber
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
	}))
	// แสดง log
	app.Use(logger.New())
	// เป็นการทำ route ของ หน้า web
	router.SetupRoutes(app)
	// ตั้งค่าว่าจะให้ server run อยุ๋ที่ port ไหน
	log.Fatal(app.Listen(":3000"))
}
