
# PokeAPI Backend en Go con Fiber y Redis

Este proyecto expone un API en **Go** usando **Fiber** que consume la [PokeAPI](https://pokeapi.co) para obtener información de los Pokémon, con soporte de **caché en Redis** para optimizar las consultas.

## 🚀 Características
- **Go Fiber** como framework web.
- **Goroutine** para cargar en segundo plano todos los Pokémon después de la primera consulta.
- **Redis** para cachear todos los datos y servir paginación localmente.
- **Variables de entorno** para configuración.
- **Paginación** en base a los datos almacenados en cache.

---

## 📂 Estructura del proyecto
```
pokeapi-backend/
├── main.go
├── routes/
│   └── pokemon.go       # Definición de rutas
├── handlers/
│   └── pokemon.go       # Lógica de negocio y conexión a PokeAPI
├── redis/
│   └── client.go        # Conexión a Redis
├── .env                 # Variables de entorno
├── go.mod
└── go.sum
```

---

## ⚙️ Requisitos

- Go 1.20+
- Redis (local o en Docker)

---

## 📦 Instalación

Clona el repositorio e instala las dependencias:

```bash
go mod tidy
```

Crea el archivo `.env`:

```env
POKEAPI_BASE=https://pokeapi.co/api/v2
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
PORT=3000
```

---

## 🐳 Correr Redis con Docker

Si no tienes Redis instalado, puedes correrlo con:

```bash
docker run -d -p 6379:6379 redis
```

---

## ▶️ Ejecutar la aplicación

```bash
go run main.go
```

La API estará disponible en:
```
http://localhost:3000/pokemon?limit=10&offset=0
```

---

## 📡 Endpoints

### `GET /pokemon?limit=10&offset=0`
- **limit**: Cantidad de Pokémon a retornar.
- **offset**: Desde qué Pokémon empezar.

#### Flujo:
1. Si es la **primera vez**, se consulta a la PokeAPI con el `limit` y `offset` indicados.
2. Se obtiene el `count` total y en **segundo plano** (`goroutine`) se consulta a la PokeAPI para obtener **todos los Pokémon** y guardarlos en Redis.
3. En consultas posteriores, se lee desde Redis y la paginación se hace localmente.

---

## 🧪 Ejemplo de Respuesta
```json
{
  "count": 1281,
  "results": [
    { "name": "bulbasaur", "url": "https://pokeapi.co/api/v2/pokemon/1/" },
    { "name": "ivysaur", "url": "https://pokeapi.co/api/v2/pokemon/2/" }
  ]
}
```

---

## 🛠 Tecnologías Usadas
- [Go Fiber](https://gofiber.io/)
- [PokeAPI](https://pokeapi.co)
- [Redis](https://redis.io/)
- [Go Redis](https://github.com/redis/go-redis)

---

## 📌 Notas
- Si cambias el `POKEAPI_BASE` en el `.env`, la API usará esa URL.
- Si quieres refrescar el cache manualmente, puedes borrar la key `all_pokemon` en Redis:  
  ```bash
  redis-cli DEL all_pokemon
  ```

---
