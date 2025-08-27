package config

import (
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/spf13/viper"
)

func CorsConfig() cors.Config {
	viper.SetDefault("app.cors", "*")

	return cors.Config{
		AllowOrigins: viper.GetString("app.cors"),
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}
}
