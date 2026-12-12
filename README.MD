# Santa Secreto

Web para organizar un amigo secreto / secret santa por tienda. Reglas del juego en [DINAMICA.md](DINAMICA.md).
Incluye personajes personalizables (SVG generado en el servidor) y el panel **Familia D'Lexus**.

Monolito en **Go** (solo librería estándar + SQLite puro Go, sin CGO): un único binario con
plantillas, CSS, fuentes e imágenes embebidos. JavaScript opcional (`static/app.js`, mejora
progresiva): todo funciona sin él. Guía visual en [docs/ui.md](docs/ui.md).

## Correr

```sh
MEGA_USER=mega MEGA_PASS='una-clave-larga' go run .
# http://localhost:8080
```

| Variable | Default | Uso |
|----------|---------|-----|
| `ADDR` | `:8080` | Dirección de escucha |
| `DB_PATH` | `santa.db` | Archivo SQLite |
| `MEGA_USER` / `MEGA_PASS` | — | Crea el mega usuario al iniciar si no existe |
| `SECURE_COOKIES` | — | `1` para cookies `Secure` (detrás de HTTPS) |

## Desplegar

```sh
CGO_ENABLED=0 go build -o santa .   # binario estático, copiar y ejecutar
```

## Desarrollo

```sh
go vet ./... && go test ./...
```
