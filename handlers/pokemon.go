package handlers

import (
	"backend-pokeapi/redisdb"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func GetPokemonList(c *fiber.Ctx) error {

	var pokeAPIBase = os.Getenv("POKEAPI_BASE")

	limitStr := c.Query("limit", "20")
	offsetStr := c.Query("offset", "0")
	search := strings.ToLower(strings.TrimSpace(c.Query("search", "")))

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "limit inválido"})
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "offset inválido"})
	}

	cached, err := redisdb.Client.Get(redisdb.Ctx, "all_pokemon").Result()
	if err == nil && cached != "" {
		var allPokemons []Pokemon
		if err := json.Unmarshal([]byte(cached), &allPokemons); err == nil {
			filtered := allPokemons

			if search != "" {
				tmp := []Pokemon{}
				for _, p := range allPokemons {
					if strings.Contains(strings.ToLower(p.Name), search) {
						tmp = append(tmp, p)
					}
				}
				filtered = tmp
			}

			count := len(filtered)

			// Paginación
			end := offset + limit
			if end > count {
				end = count
			}
			if offset > count {
				offset = count
			}
			page := filtered[offset:end]

			return c.JSON(fiber.Map{
				"count":   count,
				"results": page,
			})
		}
	}

	url := fmt.Sprintf("%s/pokemon?limit=%d&offset=%d", pokeAPIBase, limit, offset)
	resp, err := http.Get(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "No se pudo conectar a la PokeAPI"})
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return c.Status(resp.StatusCode).JSON(fiber.Map{"error": "Error en la PokeAPI"})
	}

	var data PokemonListResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error al parsear la respuesta"})
	}

	go func(count int) {
		fullURL := fmt.Sprintf("%s/pokemon?limit=%d&offset=0", pokeAPIBase, count)
		fullResp, err := http.Get(fullURL)
		if err != nil || fullResp.StatusCode != 200 {
			return
		}
		defer fullResp.Body.Close()

		var fullData PokemonListResponse
		if err := json.NewDecoder(fullResp.Body).Decode(&fullData); err != nil {
			return
		}

		// Guardamos en Redis
		bytes, _ := json.Marshal(fullData.Results)
		redisdb.Client.Set(redisdb.Ctx, "all_pokemon", string(bytes), 0)
	}(data.Count)

	return c.JSON(data)
}
