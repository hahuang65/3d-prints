package printnext

import (
	"database/sql"
	"errors"
	"io/fs"
	"net/http"
	"strings"

	_ "modernc.org/sqlite"
)

type Config struct{ Password, SigningKey, Database, ThingiverseToken string }
type App struct {
	db         *sql.DB
	access     *Access
	loginLimit attemptLimit
	Planning   *Planning
	Search     *Search
}

func New(config Config) (*App, error) {
	if config.Password == "" || config.SigningKey == "" {
		return nil, errors.New("household password and signing key are required")
	}
	db, err := sql.Open("sqlite", config.Database)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	planning, err := NewPlanning(db)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &App{db: db, access: NewAccess(config.Password, config.SigningKey), Planning: planning, Search: NewSearch(config.ThingiverseToken)}, nil
}
func (app *App) Close() error { return app.db.Close() }
func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: http:; style-src 'self'; script-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	if strings.HasPrefix(r.URL.Path, "/static/") {
		w.Header().Set("Service-Worker-Allowed", "/")
		root, _ := fs.Sub(assets, "ui")
		http.StripPrefix("/static/", http.FileServerFS(root)).ServeHTTP(w, r)
		return
	}
	if r.URL.Path == "/health" {
		if err := app.db.PingContext(r.Context()); err != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok\n"))
		return
	}
	if r.URL.Path == "/login" {
		app.login(w, r)
		return
	}
	cookie, err := r.Cookie("session")
	if err != nil || !app.access.Valid(cookie.Value) {
		if r.Header.Get("Accept") == "application/json" {
			http.Error(w, "Sign in again", http.StatusUnauthorized)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	token := app.access.signature(cookie.Value)
	if r.Method == http.MethodPost {
		app.action(w, r, token)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	app.render(w, r, token)
}
func (app *App) login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = views.ExecuteTemplate(w, "login.html", nil)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	if !app.loginLimit.allow() {
		http.Error(w, "Try again in one minute", http.StatusTooManyRequests)
		return
	}
	if !app.access.Authenticate(r.FormValue("password")) {
		http.Error(w, "Incorrect password", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: app.access.Session(), Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: int(sessionLifetime.Seconds())})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
