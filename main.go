package main

import (
	"log"
	"os"
	"backend-pokeapi/redisdb"
	"backend-pokeapi/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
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

	// Habilitar CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", // o "http://localhost:5173" para mayor seguridad
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))

	// Registrar rutas
	routes.RegisterPokemonRoutes(app)

	log.Println("Servidor corriendo en http://localhost:" + port)
	log.Fatal(app.Listen(":" + port))
}
