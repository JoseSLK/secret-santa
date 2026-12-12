# AGENTS.md

- Go monolith: `main.go` (server/routes), `handlers.go`, `auth.go`, `db.go`, `draw.go`, `avatar.go` (character catalog + SVG renderer), `characters.go` (/personaje and the Familia D'Lexus panel, served at `/` for logged-in users); `ui.go` (hashed static URLs + `picture` template helper); templates in `templates/` (`auth.html` is the shared login/register view), CSS/JS/fonts/img in `static/` (all embedded).
- Verify: `gofmt -l . && go vet ./... && go test ./...`
- Run locally: `MEGA_USER=mega MEGA_PASS=megapass123 DB_PATH=/tmp/santa.db go run .`
- CSP allows only `script-src 'self'` and no inline styles: no `style=` attributes, no inline scripts/eval. `static/app.js` is progressive enhancement only; everything must keep working without JS.
- UI guide (assets, palette, JS vs no-JS): `docs/ui.md`. Images: originals in `assets/`, regenerate `static/img/` with `tools/optimize-images.sh` and keep `images` in `ui.go` in sync.
- Anonymity rule: never add any view/query that exposes assignments (giver -> receiver) to admins or mega.
- UI text is in Spanish.
- Characters: avatar stored as a dotted code (`species.color.hat.acc.face.bg`) that doubles as the image URL `/a/{code}.svg`. Only catalog values may reach the SVG. Never show a santa's character in the anonymous mailbox.
