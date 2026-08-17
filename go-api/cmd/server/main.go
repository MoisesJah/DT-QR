package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"qr-api/internal/auth"
	"qr-api/internal/client"
	"qr-api/internal/config"
	"qr-api/internal/handler"
)

func main() {
	cfg := config.Load()

	issuer := auth.NewTokenIssuer(cfg.JWTSecret, cfg.TokenTTLMinutes)
	nodeClient := client.NewNodeClient(cfg.NodeAPIBaseURL)
	h := handler.New(cfg, issuer, nodeClient)

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")
	api.Post("/auth/token", h.IssueToken)
	api.Post("/qr", auth.Protect(issuer), h.DecomposeQR)

	log.Fatal(app.Listen(":" + cfg.Port))
}
