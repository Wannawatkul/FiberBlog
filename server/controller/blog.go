package controller

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/wannawat/moviestreaming/database"
	"github.com/wannawat/moviestreaming/model"
)

func BlogList(c fiber.Ctx) error {
	// สร้าง JSON response เบื้องต้น
	context := fiber.Map{
		"statusText": "OK",
		"msg":        "Blog List",
	}
	// ชื่อต่อ DB
	db := database.DBconn
	// records เก็บข้อมูลไปที่ model.Blog เป็น slice
	var records []model.Blog
	// เข้ส db ไป หาข้อมูลทั้งหมดที่อยู่ใน model.Blog
	db.Find(&records)

	// ใส่ข้อมูล blog ลงใน response
	context["blog_records"] = records

	c.Status(200)
	return c.JSON(context)
}

// post เป็นการสร้างข้อมูล
func BlogCreate(c fiber.Ctx) error {
	context := fiber.Map{
		"statusText": "OK",
		"msg":        "add a Blog ",
	}
	//record = รับข้อมูล Blog จาก request Blog
	record := new(model.Blog)
	// ถ้ามี error ในส่วนของ Body แล้ว error !=nil หรือก็คือมี error ให้ทำการแสดงว่า  Error in parsing requset
	if err := c.Bind().Body(&record); err != nil {
		log.Println("Error in parsing requset")
		context["statusText"] = ""
		context["msg"] = "somthing went wrong"

	}
	// บันทึกข้อมูล record ลงใน database
	result := database.DBconn.Create(record)
	if result.Error != nil {
		log.Println("Error in saving data.")
		context["statusText"] = ""
		context["msg"] = "somthing went wrong"

	}
	context["msg"] = "Record is saved successully"
	context["data"] = record

	c.Status(201)
	return c.JSON(context)

}
func Bloglistmyid(c fiber.Ctx) error {
	context := fiber.Map{
		"statusText": "OK",
		"msg":        "Get Blog by ID",
	}
	id := c.Params("id")
	var record model.Blog
	database.DBconn.Find(&record, id)
	if record.ID == 0 {
		log.Println("Record not Found")
		context["statusText"] = "Error"
		context["msg"] = "Record not Found"
		c.Status(400)
		return c.JSON(context)
	}
	context["data"] = record
	c.Status(200)
	return c.JSON(context)
}

// put เป็นการ BlogUpdate
func BlogUpdate(c fiber.Ctx) error {
	// สร้าง default response ที่ใช้ร่วมกันทุก case

	context := fiber.Map{
		"statusText": "OK",
		"msg":        "update a Blog ",
	}
	// เก็บค่า id ที่ url ไว้เป็นค่า Id
	id := c.Params("id")
	// สร้าง ค่า  record มาจาก model.Blog
	var record model.Blog
	//
	database.DBconn.First(&record, id)
	// ถ้า ID มีค่า = 0 คือไม่เจอ แสดง ว่า Record not Found  Status 400
	if record.ID == 0 {
		log.Println("Record not Found")
		context["statusText"] = "Error"
		context["msg"] = "Record not Found"
		c.Status(400)
		return c.JSON(context)
	}
	// ถ้า error เท่ากับการส่งข้อมูลไม่ต้องกับที่ตั้งไว้กับmodel.Blog ถ้ามี error ให้print Error in parsing request
	if err := c.Bind().Body(&record); err != nil {
		log.Println("Error in parsing request")
	}
	// ถ้าผ่านหมดไม่มี error จะทำการ save ลง db โดย จะมีชื่อเป็น result
	result := database.DBconn.Save(record)
	// ถ้า result มี error ไม่เท่ากับค่าว่าง  Println("Error in saveing data")
	if result.Error != nil {
		log.Println("Error in saveing data")
	}
	// ถ้าบรรทึกเสร็จจะมีข้อความ Record updated successful แล้วก็ต่อด้วย ฟรอมที่กรอก
	context["msg"] = "Record updated successful"
	context["data"] = record

	c.Status(200)
	return c.JSON(context)
}

// APi BlogDelete
func BlogDelete(c fiber.Ctx) error {
	// สร้าง default response ต้องอัปเดต statusText และ msg ก่อน return ทุกครั้ง
	context := fiber.Map{
		"statusText": "OK",
		"msg":        "Delete Blog for the give ID",
	}
	// เก็บ id จาก url ไว้ในตัวแปร id
	id := c.Params("id")
	// สร้างตัวแปร record โดย รูปแบบจะมาจาก model.Blog
	var record model.Blog
	// ค้นหา record มาจาก id
	database.DBconn.First(&record, id)
	// ถ้า record:id มีค่าเท่ากับ 0 หรือไม่เจอจะทำการ print Record not Found"
	if record.ID == 0 {
		log.Println("Record not Found")
		context["statusText"] = "Somethine wort"
		context["msg"] = "Record not Found"
		c.Status(400)
		return c.JSON(context)
	}
	// สั่งลบ record ออกจาก db แล้วเก็บผลลัพธ์ไว้ใน result เพื่อเช็ค error
	result := database.DBconn.Delete(record)
	// ถ้า result.error ไม่เท่ากับค่าว่างหรือ มีerror แสดง Error Delete
	if result.Error != nil {
		log.Println("Error Delete")
		context["statusText"] = "Error"
		context["msg"] = "Error Delete"
		c.Status(500)
		return c.JSON(context)
	}

	//ถ้าลบสำเร็จ จะแสดง Record Delete successful แล้วตามด้วย ข้อมูลจาก record
	context["statusText"] = "Record Delete successful"
	context["msg"] = "Record Delete successful"
	context["data"] = record

	c.Status(200)
	return c.JSON(context)
}
