package main

import (
	"log"
	"os"
	"backend-pokeapi/redisdb"
	"backend-pokeapi/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	redisdb.InitRedis()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	app := fiber.New()
	routes.RegisterPokemonRoutes(app)

	log.Println("Servidor corriendo en http://localhost:" + port)
	log.Fatal(app.Listen(":" + port))
}
