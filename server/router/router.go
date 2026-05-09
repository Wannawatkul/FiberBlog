package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/wannawat/moviestreaming/controller"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", controller.BlogList)
	app.Get("/:id", controller.Bloglistmyid)
	app.Post("/", controller.BlogCreate)
	app.Put("/:id", controller.BlogUpdate)
	app.Delete("/:id", controller.BlogDelete)
}
