# AGENTS.md

- Go monolith: `main.go` (server/routes), `handlers.go`, `auth.go`, `db.go`, `draw.go`, `avatar.go` (character catalog + SVG renderer), `characters.go` (/personaje and the Familia D'Lexus panel, served at `/` for logged-in users); templates in `templates/`, CSS in `static/` (both embedded).
- Verify: `gofmt -l . && go vet ./... && go test ./...`
- Run locally: `MEGA_USER=mega MEGA_PASS=megapass123 DB_PATH=/tmp/santa.db go run .`
- CSP forbids scripts and inline styles: keep UI JS-free, no `style=` attributes.
- Anonymity rule: never add any view/query that exposes assignments (giver -> receiver) to admins or mega.
- UI text is in Spanish.
- Characters: avatar stored as a dotted code (`species.color.hat.acc.face.bg`) that doubles as the image URL `/a/{code}.svg`. Only catalog values may reach the SVG. Never show a santa's character in the anonymous mailbox.
