package printnext

import (
	"crypto/hmac"
	"embed"
	"html/template"
	"net/http"
	"net/url"
)

//go:embed ui/*
var assets embed.FS
var views = template.Must(template.ParseFS(assets, "ui/*.html"))

type Page struct {
	Title, View, CSRF             string
	SearchMessage, SearchFallback string
	Entries                       []Entry
	Models                        []Model
	Group                         Group
	Query                         string
	Groups                        []Page
	Status                        string
	HasMore                       bool
}

const noticeParameter = "notice"

const (
	noticeAdded         = "added"
	noticeAlreadyQueued = "already-queued"
	noticeCompleted     = "completed"
	noticeRequeued      = "requeued"
	noticeDeleted       = "deleted"
)

var successNotices = map[string]string{
	noticeAdded:         "Added to the queue.",
	noticeAlreadyQueued: "Already in the queue.",
	noticeCompleted:     "Print marked complete.",
	noticeRequeued:      "Added back to the queue.",
	noticeDeleted:       "Deleted from history.",
}

func (app *App) render(w http.ResponseWriter, r *http.Request, token string) {
	page := Page{Title: "Print queue", View: "queue", CSRF: token, Status: successNotices[r.URL.Query().Get(noticeParameter)]}
	var err error
	switch r.URL.Path {
	case "/":
		page.Entries, err = app.Planning.Queue()
	case "/history":
		page.Title = "Print history"
		page.View = "history"
		page.Entries, err = app.Planning.History()
	case "/search/source":
		app.sourceResponse(w, r, token)
		return
	case "/search":
		page.Title = "Find a model"
		page.View = "search"
		page.Query = r.URL.Query().Get("q")
		if len(page.Query) > 200 {
			http.Error(w, "Search is too long", 400)
			return
		}
		page.Query = normalizeSearchQuery(page.Query)
		if page.Query != "" {
			groups := app.Search.Groups(r.Context(), page.Query)
			page.Models = interleavedModels(groups)
			page.HasMore = canSearchContinue(groups)
			page.SearchMessage, page.SearchFallback = searchNotice(groups, len(page.Models))
			for _, group := range groups {
				page.Groups = append(page.Groups, Page{Group: group})
			}
		}
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to read queue", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err = views.ExecuteTemplate(w, "page.html", page); err != nil {
		return
	}
}
func (app *App) action(w http.ResponseWriter, r *http.Request, token string) {
	if err := r.ParseForm(); err != nil || !hmac.Equal([]byte(r.FormValue("csrf")), []byte(token)) {
		http.Error(w, "Invalid form token", http.StatusForbidden)
		return
	}
	result, err := app.applyAction(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, successRedirect(result.target, actionNotice(r.URL.Path, result.duplicate)), http.StatusSeeOther)
}

func actionNotice(path string, duplicate bool) string {
	switch path {
	case "/queue/add":
		if duplicate {
			return noticeAlreadyQueued
		}
		return noticeAdded
	case "/queue/complete":
		return noticeCompleted
	case "/history/requeue":
		if duplicate {
			return noticeAlreadyQueued
		}
		return noticeRequeued
	case "/history/delete":
		return noticeDeleted
	default:
		return ""
	}
}

func successRedirect(target, notice string) string {
	if notice == "" {
		return target
	}
	redirectURL, err := url.Parse(target)
	if err != nil {
		return target
	}
	query := redirectURL.Query()
	query.Set(noticeParameter, notice)
	redirectURL.RawQuery = query.Encode()
	return redirectURL.String()
}
