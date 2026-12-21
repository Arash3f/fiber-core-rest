package app

import (
	"fiber-core-rest/docs"
	"fiber-core-rest/internal/config"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

func mountDocs(application *fiber.App, cfg config.Config) {
	docsPath := "/" + cfg.SwaggerDocs
	uiPath := "/" + cfg.SwaggerPath

	application.Get(docsPath, func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		return c.SendString(docs.SwaggerInfo.ReadDoc())
	})

	application.Get(uiPath, func(c *fiber.Ctx) error {
		return c.Redirect(uiPath+"/index.html", fiber.StatusFound)
	})
	application.Get(uiPath+"/*", fiberSwagger.FiberWrapHandler(fiberSwagger.URL(docsPath)))
}
