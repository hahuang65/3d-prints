package printnext

import (
	"errors"
	"net/http"
	"strconv"
)

type actionResult struct {
	target    string
	duplicate bool
}

func (app *App) applyAction(r *http.Request) (actionResult, error) {
	switch r.URL.Path {
	case "/queue/add":
		return app.addModel(r)
	case "/queue/reorder":
		return app.saveOrder(r)
	case "/queue/complete":
		return app.mutateEntry(r, app.Planning.Complete, "/history")
	case "/queue/remove":
		return app.mutateEntry(r, app.Planning.Remove, "/")
	case "/history/requeue":
		return app.requeuePrint(r)
	case "/history/delete":
		if r.FormValue("confirm") != "delete" {
			return actionResult{}, errors.New("deletion needs confirmation")
		}
		return app.mutateEntry(r, app.Planning.Delete, "/history")
	default:
		return actionResult{}, errors.New("unknown action")
	}
}
func (app *App) addModel(r *http.Request) (actionResult, error) {
	model := Model{URL: r.FormValue("url"), Title: r.FormValue("title"), Creator: r.FormValue("creator"), Thumbnail: r.FormValue("thumbnail")}
	if err := app.Search.Metadata.ValidateLink(r.Context(), model.URL); err != nil {
		return actionResult{}, err
	}
	if model.Title == "" {
		enriched, lookupErr := app.Search.Metadata.LookupModel(r.Context(), model.URL)
		if errors.Is(lookupErr, ErrUnsafeLink) {
			return actionResult{}, ErrUnsafeLink
		}
		if lookupErr == nil {
			model = enriched
		}
	}
	entry, duplicate, err := app.Planning.Add(model)
	if err != nil {
		return actionResult{}, err
	}
	target := "/"
	if duplicate {
		target += "#entry-" + strconv.FormatInt(entry.ID, 10)
	}
	return actionResult{target: target, duplicate: duplicate}, nil
}
func (app *App) requeuePrint(r *http.Request) (actionResult, error) {
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		return actionResult{}, errors.New("invalid history entry")
	}
	entry, duplicate, err := app.Planning.Requeue(id)
	if err != nil {
		return actionResult{}, errors.New("unable to requeue print")
	}
	return actionResult{target: "/#entry-" + strconv.FormatInt(entry.ID, 10), duplicate: duplicate}, nil
}
func (app *App) saveOrder(r *http.Request) (actionResult, error) {
	ids := []int64{}
	for _, value := range r.Form["id"] {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return actionResult{}, errors.New("invalid queue order")
		}
		ids = append(ids, id)
	}
	return actionResult{target: "/"}, app.Planning.Reorder(ids)
}
func (app *App) mutateEntry(r *http.Request, mutation func(int64) error, target string) (actionResult, error) {
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		return actionResult{}, errors.New("invalid entry")
	}
	return actionResult{target: target}, mutation(id)
}
