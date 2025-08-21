package routes

import (
	"backend-pokeapi/handlers"

	"github.com/gofiber/fiber/v2"
)

func RegisterPokemonRoutes(app *fiber.App) {
	api := app.Group("/pokemon")
	api.Get("/", handlers.GetPokemonList) // GET /pokemon
}
