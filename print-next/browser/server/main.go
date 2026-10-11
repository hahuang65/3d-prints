// This executable is only the browser-test fixture, not the deployable service.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"printnext"
)

func main() {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Variables struct{ Offset int } }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			w.WriteHeader(403)
			return
		}
		entries := []map[string]any{}
		for index := range 12 {
			entries = append(entries, map[string]any{"id": fmt.Sprint(request.Variables.Offset + index + 2000), "name": fmt.Sprintf("Cable organizer %d", index), "slug": "organizer", "image": map[string]string{"filePath": "clip.png"}})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"result": map[string]any{"items": entries}}})
	}))
	defer upstream.Close()
	app, err := printnext.New(printnext.Config{Password: os.Getenv("HOUSEHOLD_PASSWORD"), SigningKey: os.Getenv("SESSION_KEY"), Database: os.Getenv("DATABASE_PATH")})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	app.Search.Metadata.Lookup = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("8.8.8.8")}}, nil
	}
	app.Search.PrintablesURL = upstream.URL
	app.Search.MakerWorldURL = upstream.URL
	log.Fatal(http.ListenAndServe(os.Getenv("LISTEN_ADDRESS"), app))
}
