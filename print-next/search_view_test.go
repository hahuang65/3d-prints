package printnext

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func mixedSearchApp(t *testing.T) *App {
	t.Helper()
	app := testApp(t)
	app.Search.Token = "test-token"
	app.Search.Client.Transport = searchRequestHandler(func(request *http.Request) (*http.Response, error) {
		body := `{"hits":[{"id":31,"name":"TV first"}]}`
		switch request.URL.Host {
		case "api.bambulab.com":
			body = `{"hits":[{"id":11,"title":"MW first","designCreator":{"name":"Maker"}},{"id":12,"title":"MW next"}]}`
		case "api.printables.com":
			body = `{"data":{"result":{"items":[{"id":"21","name":"PL first","slug":"first"},{"id":"22","name":"PL next","slug":"next"}]}}}`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	return app
}

func TestSearchTrimsSubmittedAndContinuationQueries(t *testing.T) {
	for _, scenario := range []struct{ name, boundary string }{
		{"ordinary spaces", " "},
		{"U+FEFF", "\uFEFF"},
		{"U+0085", "\u0085"},
		{"Unicode spaces", "\t\n\v\f\r\u00A0\u1680\u2000\u200A\u2028\u2029\u202F\u205F\u3000"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			assertSubmittedAndContinuationQueries(t, scenario.boundary+"clip"+scenario.boundary)
		})
	}
}

func assertSubmittedAndContinuationQueries(t *testing.T, query string) {
	t.Helper()
	app := mixedSearchApp(t)
	original := app.Search.Client.Transport
	queries := make(chan string, 3)
	app.Search.Client.Transport = searchRequestHandler(func(req *http.Request) (*http.Response, error) {
		query := req.URL.Query().Get("keyword")
		switch req.URL.Host {
		case "api.printables.com":
			var payload struct{ Variables struct{ Query string } }
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				return nil, err
			}
			query = payload.Variables.Query
		case "api.thingiverse.com":
			query = strings.TrimPrefix(req.URL.Path, "/search/")
		}
		queries <- query
		return original.RoundTrip(req)
	})
	cookie := login(t, app)
	encodedQuery := url.QueryEscape(query)
	paths := []string{"/search?q=" + encodedQuery}
	for _, source := range []string{"MakerWorld", "Printables", "Thingiverse"} {
		paths = append(paths, "/search/source?source="+source+"&q="+encodedQuery+"&offset=12")
	}
	for _, path := range paths {
		response := request(app, "GET", path, nil, cookie)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, response.Code)
		}
		count := 1
		if path == paths[0] {
			count = 3
		}
		for range count {
			if query := <-queries; query != "clip" {
				t.Fatalf("%s: source received query %q, want clip", path, query)
			}
		}
	}
}

func TestSubmittedSearchRetainsQueryLimitsBeforeTrimming(t *testing.T) {
	for _, scenario := range []struct {
		name, query string
		status      int
		signedIn    bool
	}{
		{"whitespace only", "%20%20", http.StatusOK, true},
		{"U+FEFF only", url.QueryEscape("\uFEFF"), http.StatusOK, true},
		{"U+0085 only", url.QueryEscape("\u0085"), http.StatusOK, true},
		{"mixed boundaries only", url.QueryEscape("\uFEFF \u0085\u3000"), http.StatusOK, true},
		{"raw length limit", "%20" + strings.Repeat("c", 200) + "%20", http.StatusBadRequest, true},
		{"requires authentication", "%20clip%20", http.StatusSeeOther, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			app := mixedSearchApp(t)
			original := app.Search.Client.Transport
			app.Search.Client.Transport = searchRequestHandler(func(req *http.Request) (*http.Response, error) {
				t.Error("search must not request a source")
				return original.RoundTrip(req)
			})
			var cookie *http.Cookie
			if scenario.signedIn {
				cookie = login(t, app)
			}
			response := request(app, "GET", "/search?q="+scenario.query, nil, cookie)
			if response.Code != scenario.status {
				t.Fatalf("status %d, want %d", response.Code, scenario.status)
			}
		})
	}
}

func TestSearchCardsEscapeExternalTitlesAndCreatorNames(t *testing.T) {
	app := mixedSearchApp(t)
	app.Search.Client.Transport = searchRequestHandler(func(request *http.Request) (*http.Response, error) {
		body := `{"hits":[{"id":11,"title":"<script>attack()</script>","designCreator":{"name":"<img src=x onerror=attack()>"}}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	response := request(app, "GET", "/search/source?source=MakerWorld&q=clip", nil, login(t, app))
	body := response.Body.String()
	if !strings.Contains(body, "&lt;script&gt;attack()&lt;/script&gt;") || strings.Contains(body, "<script>attack()") || strings.Contains(body, "<img src=x") {
		t.Fatal("external text was not safely rendered")
	}
}

func TestSubmittedSearchShowsOneClearSummaryAndFallback(t *testing.T) {
	for _, scenario := range []struct {
		name, path, message                 string
		empty, partial, allFailed, fallback bool
	}{
		{name: "before query", path: "/search"},
		{name: "no matches", path: "/search?q=clip", empty: true, message: "No models found."},
		{name: "partial failure", path: "/search?q=clip", partial: true, message: "Some model sources are unavailable.", fallback: true},
		{name: "total failure", path: "/search?q=clip", allFailed: true, message: "Search is unavailable.", fallback: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			app := mixedSearchApp(t)
			original := app.Search.Client.Transport
			app.Search.Client.Transport = searchRequestHandler(func(request *http.Request) (*http.Response, error) {
				response, err := original.RoundTrip(request)
				if scenario.allFailed || (scenario.partial && request.URL.Host == "api.bambulab.com") {
					response.StatusCode = http.StatusServiceUnavailable
				}
				if scenario.empty {
					_ = response.Body.Close()
					response.Body = io.NopCloser(strings.NewReader(`{"hits":[],"data":{"result":{"items":[]}}}`))
				}
				return response, err
			})
			body := request(app, "GET", scenario.path, nil, login(t, app)).Body.String()
			if scenario.message != "" && strings.Count(body, scenario.message) != 1 {
				t.Fatalf("missing single summary: %s", scenario.message)
			}
			if scenario.fallback && !strings.Contains(body, `href="https://makerworld.com/en/search/models?keyword=clip"`) {
				t.Fatal("MakerWorld fallback is missing")
			}
			if scenario.path == "/search" && strings.Contains(body, "No models found") {
				t.Fatal("empty state shown before a query")
			}
		})
	}
}

func TestSearchResultsIdentifyOnlyMakerWorld(t *testing.T) {
	app := mixedSearchApp(t)
	cookie := login(t, app)
	for _, route := range []struct {
		path   string
		badges int
	}{
		{"/search?q=clip", 2},
		{"/search/source?source=MakerWorld&q=clip", 2},
		{"/search/source?source=Printables&q=clip", 0},
		{"/search/source?source=Thingiverse&q=clip", 0},
	} {
		t.Run(route.path, func(t *testing.T) {
			response := request(app, "GET", route.path, nil, cookie)
			body := response.Body.String()
			if strings.Count(body, `class="makerworld-badge"`) != route.badges {
				t.Fatalf("wrong MakerWorld badges: %s", body)
			}
			for _, source := range []string{"MakerWorld", "Printables", "Thingiverse"} {
				if strings.Contains(body, "<h2>"+source+"</h2>") {
					t.Fatalf("source heading remains: %s", source)
				}
			}
		})
	}
}

func TestSubmittedSearchInterleavesModelsInEachSourcesOrder(t *testing.T) {
	app := mixedSearchApp(t)
	response := request(app, "GET", "/search?q=clip", nil, login(t, app))
	body := response.Body.String()
	previous := -1
	for _, title := range []string{"MW first", "PL first", "TV first", "MW next", "PL next"} {
		position := strings.Index(body, "<h2>"+title+"</h2>")
		if position <= previous {
			t.Fatalf("models not interleaved in source order: %s at %d after %d", title, position, previous)
		}
		previous = position
	}
}
