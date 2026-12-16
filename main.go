package main

import (
	"crypto/sha256"
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

type App struct {
	db            *sql.DB
	pages         map[string]*template.Template
	secureCookies bool
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	db, err := openDB(env("DB_PATH", "santa.db"))
	if err != nil {
		log.Fatal(err)
	}
	app := &App{db: db, pages: loadPages(), secureCookies: os.Getenv("SECURE_COOKIES") == "1"}
	if err := app.bootstrapMega(os.Getenv("MEGA_USER"), os.Getenv("MEGA_PASS")); err != nil {
		log.Fatal(err)
	}
	go app.cleanSessions()

	addr := env("ADDR", ":"+env("PORT", "8080"))
	srv := &http.Server{
		Addr:              addr,
		Handler:           securityHeaders(sameOrigin(app.routes())),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("Santa Secreto escuchando en %s", addr)
	log.Fatal(srv.ListenAndServe())
}

// assetURL appends a content hash so browsers fetch new CSS after every change.
func assetURL(name string) string {
	data, _ := staticFS.ReadFile("static/" + name)
	sum := sha256.Sum256(data)
	return fmt.Sprintf("/static/%s?v=%x", name, sum[:6])
}

func loadPages() map[string]*template.Template {
	assets := staticAssets()
	funcs := template.FuncMap{
		"asset":   func(name string) string { return assets[name] },
		"picture": pictureFunc(assets),
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i].(string)] = kv[i+1]
			}
			return m
		},
		"pct": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a * 100 / b
		},
		"thread": func(msgs []Message, mine bool) map[string]any {
			return map[string]any{"Msgs": msgs, "Mine": mine}
		},
	}
	pages := map[string]*template.Template{}
	for _, p := range []string{"login", "register", "me", "admin", "mega", "character", "family", "notfound"} {
		files := []string{"templates/layout.html", "templates/" + p + ".html"}
		if p == "login" || p == "register" {
			files = append(files, "templates/auth.html")
		}
		pages[p] = template.Must(template.New("layout.html").Funcs(funcs).ParseFS(templateFS, files...))
	}
	return pages
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheForever(http.FileServerFS(static))))

	mux.HandleFunc("GET /a/{code}", a.avatarImage)
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /login", a.loginPage)
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /register", a.registerPage)
	mux.HandleFunc("POST /register", a.register)
	mux.HandleFunc("POST /logout", a.logout)

	mux.HandleFunc("GET /me", a.require(a.mePage, "admin", "player"))
	mux.HandleFunc("POST /me/wishes", a.require(a.saveWishes, "admin", "player"))
	mux.HandleFunc("POST /me/ready", a.require(a.toggleReady, "admin", "player"))
	mux.HandleFunc("POST /me/msg", a.require(a.sendMessage, "admin", "player"))
	mux.HandleFunc("POST /me/reveal", a.require(a.revealGift, "admin", "player"))

	mux.HandleFunc("GET /personaje", a.require(a.characterPage, "admin", "player"))
	mux.HandleFunc("POST /personaje", a.require(a.saveCharacter, "admin", "player"))
	mux.HandleFunc("POST /personaje/random", a.require(a.randomCharacter, "admin", "player"))
	mux.HandleFunc("GET /familia", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/?"+r.URL.RawQuery, http.StatusMovedPermanently)
	})

	mux.HandleFunc("GET /admin", a.require(a.adminPage, "admin"))
	mux.HandleFunc("POST /admin/settings", a.require(a.adminSettings, "admin"))
	mux.HandleFunc("POST /admin/draw", a.require(a.adminDraw, "admin"))
	mux.HandleFunc("POST /admin/reset", a.require(a.adminReset, "admin"))
	mux.HandleFunc("POST /admin/participate", a.require(a.adminParticipate, "admin"))
	mux.HandleFunc("POST /admin/remove/{id}", a.require(a.adminRemove, "admin"))
	mux.HandleFunc("POST /admin/users/{id}/password", a.require(a.adminResetUserPassword, "admin"))

	mux.HandleFunc("GET /mega", a.require(a.megaPage, "mega"))
	mux.HandleFunc("POST /mega/stores", a.require(a.megaCreateStore, "mega"))
	mux.HandleFunc("POST /mega/stores/{id}/admin", a.require(a.megaSetAdmin, "mega"))
	mux.HandleFunc("POST /mega/stores/{id}/password", a.require(a.megaResetAdminPassword, "mega"))
	mux.HandleFunc("POST /mega/stores/{id}/code", a.require(a.megaNewCode, "mega"))
	mux.HandleFunc("POST /mega/stores/{id}/delete", a.require(a.megaDeleteStore, "mega"))
	mux.HandleFunc("/", a.notFound)
	return mux
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func cacheForever(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		next.ServeHTTP(w, r)
	})
}

func (a *App) bootstrapMega(username, password string) error {
	var n int
	a.db.QueryRow(`SELECT count(*) FROM users WHERE role = 'mega'`).Scan(&n)
	if username == "" || password == "" {
		if n == 0 {
			log.Print("ADVERTENCIA: no existe mega usuario. Define MEGA_USER y MEGA_PASS para crearlo.")
		}
		return nil
	}
	if _, err := getUserByUsername(a.db, username); err == nil {
		return nil
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	_, err = a.db.Exec(`INSERT INTO users(username, name, pass_hash, role) VALUES (?, ?, ?, 'mega')`, username, "Mega Santa", hash)
	if err == nil {
		log.Printf("Mega usuario %q creado.", username)
	}
	return err
}

func (a *App) cleanSessions() {
	for {
		a.db.Exec(`DELETE FROM sessions WHERE expires <= ?`, time.Now().UTC().Format(time.RFC3339))
		time.Sleep(time.Hour)
	}
}
