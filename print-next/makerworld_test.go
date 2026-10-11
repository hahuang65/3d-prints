package printnext

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type searchRequestHandler func(*http.Request) (*http.Response, error)

func (handler searchRequestHandler) RoundTrip(request *http.Request) (*http.Response, error) {
	return handler(request)
}

func TestMakerWorldSearchUsesAnonymousBambuCloudRoute(t *testing.T) {
	search := NewSearch("test-thingiverse-token")
	search.Client.Transport = searchRequestHandler(func(request *http.Request) (*http.Response, error) {
		status, body := http.StatusForbidden, ""
		if request.URL.Host == "api.bambulab.com" && request.URL.Path == "/v1/search-service/select/design2" && request.Header.Get("Authorization") == "" {
			status = http.StatusOK
			body = `{"hits":[{"id":12,"title":"Cube"}],"total":1}`
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	group := search.Source(context.Background(), "MakerWorld", "cube", 0)
	if group.Error != "" || len(group.Models) != 1 {
		t.Fatalf("anonymous cloud search failed: %+v", group)
	}
}

func TestHouseholdQueuesMakerWorldSearchResultWithCreator(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"hits":[{"id":12,"title":"Cable clip","designCreator":{"name":"Design maker"}}],"total":1}`))
	}))
	defer upstream.Close()
	app := testApp(t)
	app.Search.MakerWorldURL = upstream.URL
	cookie := login(t, app)
	results := request(app, "GET", "/search/source?source=MakerWorld&q=cable+clip", nil, cookie)
	if results.Code != http.StatusOK || !strings.Contains(results.Body.String(), "by Design maker") {
		t.Fatalf("search result did not show the creator: %d %s", results.Code, results.Body.String())
	}
	added := request(app, "POST", "/queue/add", url.Values{
		"url": {"https://makerworld.com/en/models/12"}, "title": {"Cable clip"},
		"creator": {"Design maker"}, "csrf": {app.access.signature(cookie.Value)},
	}, cookie)
	queue := request(app, "GET", "/", nil, cookie)
	if added.Code != http.StatusSeeOther || !strings.Contains(queue.Body.String(), "by Design maker") {
		t.Fatalf("queued search result did not retain the creator: %d %s", added.Code, queue.Body.String())
	}
}

func TestMakerWorldResultsIncludeDesignCreatorNames(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"hits":[{"id":12,"title":"Cable clip","cover":"https://makerworld.bblmw.com/clip.png","designCreator":{"name":"Design maker"}}],"total":1}`))
	}))
	defer upstream.Close()
	search := NewSearch("")
	search.MakerWorldURL = upstream.URL
	group := search.Source(context.Background(), "MakerWorld", "cable clip", 0)
	if group.Error != "" || len(group.Models) != 1 || group.Models[0].Creator != "Design maker" {
		t.Fatalf("design creator omitted: %+v", group)
	}
}
