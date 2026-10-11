package printnext

import (
	"net/http"
	"strconv"
	"strings"
	"unicode"
)

const maxSearchOffset = 1200

func normalizeSearchQuery(query string) string {
	return strings.TrimFunc(query, func(character rune) bool {
		return unicode.IsSpace(character) || character == '\uFEFF'
	})
}

func (app *App) sourceResponse(w http.ResponseWriter, r *http.Request, token string) {
	query := normalizeSearchQuery(r.URL.Query().Get("q"))
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if r.URL.Query().Get("offset") == "" {
		offset = 0
		err = nil
	}
	if query == "" || len(query) > 200 || err != nil || offset < 0 || offset > maxSearchOffset {
		http.Error(w, "Invalid search", 400)
		return
	}
	source := r.URL.Query().Get("source")
	group := app.Search.Source(r.Context(), source, query, offset)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = views.ExecuteTemplate(w, "group.html", Page{CSRF: token, Group: group, Models: group.Models})
}
