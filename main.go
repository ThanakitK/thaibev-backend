package main

import (
	"backend/config"
	"backend/core/handlers"
	"backend/core/repositories"
	"backend/core/services"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/spf13/viper"
)

func init() {
	config.NewAppInitEnvironment()
}

func main() {
	db := config.NewAppDatabase()

	infoRepo := repositories.NewInfoRepository(db, "info")

	infoSrv := services.NewInfoService(infoRepo)

	infoHand := handlers.NewInfoHandler(infoSrv)

	app := fiber.New()
	app.Use(cors.New(config.CorsConfig()))

	app.Post("/api/create", infoHand.Create)
	app.Get("/api/get", infoHand.Gets)

	port := viper.GetString("app.port")
	env := strings.ToLower(viper.GetString("app.env"))
	if env == "dev" || env == "development" {
		app.Listen("localhost:" + port)
	} else {
		app.Listen(":" + port)
	}
}
