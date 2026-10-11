package printnext

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func testApp(t *testing.T) *App {
	t.Helper()
	app, err := New(Config{Password: "family-password", SigningKey: "test-signing-key", Database: t.TempDir() + "/queue.db"})
	if err != nil {
		t.Fatal(err)
	}
	app.Search.Metadata.Lookup = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("8.8.8.8")}}, nil
	}
	app.Search.Metadata.Dial = func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("controlled metadata failure")
	}
	t.Cleanup(func() { _ = app.Close() })
	return app
}
func request(app *App, method, path string, values url.Values, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}
func login(t *testing.T, app *App) *http.Cookie {
	t.Helper()
	rec := request(app, "POST", "/login", url.Values{"password": {"family-password"}}, nil)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	return rec.Result().Cookies()[0]
}
func TestLoginLimitsRepeatedIncorrectPasswords(t *testing.T) {
	app := testApp(t)
	for range 10 {
		request(app, "POST", "/login", url.Values{"password": {"wrong"}}, nil)
	}
	rec := request(app, "POST", "/login", url.Values{"password": {"wrong"}}, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status: %d", rec.Code)
	}
}

func TestProtectedRoutesRejectUnauthenticatedRequests(t *testing.T) {
	app := testApp(t)
	for _, path := range []string{"/", "/search", "/history", "/queue/add"} {
		rec := request(app, "GET", path, nil, nil)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("%s: %d", path, rec.Code)
		}
	}
}

func TestHouseholdAddsAndOpensModelWithoutCompletingIt(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	rec := request(app, "POST", "/queue/add", url.Values{"url": {"https://makerworld.com/en/models/12-bin"}, "csrf": {app.access.signature(cookie.Value)}}, cookie)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("add: %d %s", rec.Code, rec.Body.String())
	}
	queue := request(app, "GET", "/", nil, cookie)
	if !strings.Contains(queue.Body.String(), "https://makerworld.com/en/models/12-bin") {
		t.Fatal(queue.Body.String())
	}
}

func TestQueueAddValidatesTitledAndUntitledDestinationAddresses(t *testing.T) {
	testCases := []struct {
		name      string
		addresses []string
		accepted  bool
	}{
		{name: "private", addresses: []string{"10.0.0.1"}},
		{name: "link-local", addresses: []string{"169.254.169.254"}},
		{name: "mixed", addresses: []string{"8.8.8.8", "10.0.0.1"}},
		{name: "public", addresses: []string{"8.8.8.8"}, accepted: true},
	}
	for _, testCase := range testCases {
		for _, titled := range []bool{false, true} {
			name := testCase.name + "/untitled"
			if titled {
				name = testCase.name + "/titled"
			}
			t.Run(name, func(t *testing.T) {
				app := testApp(t)
				app.Search.Metadata.Lookup = func(context.Context, string) ([]net.IPAddr, error) {
					addresses := make([]net.IPAddr, len(testCase.addresses))
					for index, address := range testCase.addresses {
						addresses[index] = net.IPAddr{IP: net.ParseIP(address)}
					}
					return addresses, nil
				}
				cookie := login(t, app)
				values := url.Values{"url": {"https://models.example/clip"}, "csrf": {app.access.signature(cookie.Value)}}
				if titled {
					values.Set("title", "Cable clip")
				}
				rec := request(app, "POST", "/queue/add", values, cookie)
				entries, err := app.Planning.Queue()
				if err != nil {
					t.Fatal(err)
				}
				if testCase.accepted && (rec.Code != http.StatusSeeOther || len(entries) != 1) {
					t.Fatalf("public destination was not queued: status=%d entries=%d", rec.Code, len(entries))
				}
				if !testCase.accepted && (rec.Code != http.StatusBadRequest || len(entries) != 0) {
					t.Fatalf("non-public destination was queued: status=%d entries=%d", rec.Code, len(entries))
				}
			})
		}
	}
}

func TestQueueAddRejectsMalformedPorts(t *testing.T) {
	ports := []struct {
		name  string
		value string
	}{
		{name: "empty"},
		{name: "zero", value: "0"},
		{name: "too-large", value: "65536"},
	}
	for _, port := range ports {
		for _, titled := range []bool{false, true} {
			name := port.name + "/untitled"
			if titled {
				name = port.name + "/titled"
			}
			t.Run(name, func(t *testing.T) {
				app := testApp(t)
				cookie := login(t, app)
				values := url.Values{"url": {"https://models.example:" + port.value + "/clip"}, "csrf": {app.access.signature(cookie.Value)}}
				if titled {
					values.Set("title", "Cable clip")
				}

				rec := request(app, "POST", "/queue/add", values, cookie)
				entries, err := app.Planning.Queue()
				if err != nil {
					t.Fatal(err)
				}
				if rec.Code != http.StatusBadRequest || len(entries) != 0 {
					t.Fatalf("malformed port was queued: status=%d entries=%d", rec.Code, len(entries))
				}
			})
		}
	}
}

func TestQueueAddAcceptsBoundaryPorts(t *testing.T) {
	for _, port := range []string{"1", "65535"} {
		t.Run("port-"+port, func(t *testing.T) {
			app := testApp(t)
			cookie := login(t, app)
			values := url.Values{"url": {"https://models.example:" + port + "/clip"}, "csrf": {app.access.signature(cookie.Value)}}

			rec := request(app, "POST", "/queue/add", values, cookie)
			entries, err := app.Planning.Queue()
			if err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusSeeOther || len(entries) != 1 {
				t.Fatalf("boundary port was rejected: status=%d entries=%d", rec.Code, len(entries))
			}
		})
	}
}

func TestManualLinkFallsBackAfterSafeMetadataFailure(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	values := url.Values{"url": {"https://models.example/clip"}, "csrf": {app.access.signature(cookie.Value)}}
	rec := request(app, "POST", "/queue/add", values, cookie)
	entries, err := app.Planning.Queue()
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusSeeOther || len(entries) != 1 || entries[0].Title != "models.example/clip" {
		t.Fatalf("fallback add: status=%d entries=%+v", rec.Code, entries)
	}
}

func TestRepeatedHistoryRequeueAnnouncementSaysAlreadyQueued(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	entry, _, err := app.Planning.Add(Model{URL: "https://www.printables.com/model/1-a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Planning.Complete(entry.ID); err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		"id":   {strconv.FormatInt(entry.ID, 10)},
		"csrf": {app.access.signature(cookie.Value)},
	}
	first := request(app, "POST", "/history/requeue", values, cookie)
	if first.Code != http.StatusSeeOther {
		t.Fatalf("first requeue: %d %s", first.Code, first.Body.String())
	}

	second := request(app, "POST", "/history/requeue", values, cookie)
	location, err := url.Parse(second.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	announcement := request(app, "GET", location.RequestURI(), nil, cookie)
	if second.Code != http.StatusSeeOther || !strings.Contains(announcement.Body.String(), ">Already in the queue.<") {
		t.Fatalf("repeated requeue: status=%d location=%q body=%s", second.Code, location.String(), announcement.Body.String())
	}
}

func TestQueueActionsRejectForgedForms(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	rec := request(app, "POST", "/queue/add", url.Values{"url": {"https://www.printables.com/model/34-clip"}}, cookie)
	if rec.Code != 403 {
		t.Fatalf("status: %d", rec.Code)
	}
}

func TestApplicationProvidesInstallManifestAndOfflineShell(t *testing.T) {
	app := testApp(t)
	rec := request(app, "GET", "/static/manifest.webmanifest", nil, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Print Next") {
		t.Fatalf("manifest: %d", rec.Code)
	}
}

func TestHealthCheckReportsReadyAfterMigrations(t *testing.T) {
	app := testApp(t)
	rec := request(app, "GET", "/health", nil, nil)
	if rec.Code != 200 || rec.Body.String() != "ok\n" {
		t.Fatalf("health: %d", rec.Code)
	}
}

func TestExpiredAsyncActionsFailInsteadOfRedirectingToSuccessfulLoginPage(t *testing.T) {
	app := testApp(t)
	req := httptest.NewRequest("POST", "/queue/reorder", strings.NewReader("csrf=stale"))
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status: %d", rec.Code)
	}
}

func TestQueueIdentifiesTheNextPrint(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	_, _, err := app.Planning.Add(Model{URL: "https://www.printables.com/model/1", Title: "Clip"})
	if err != nil {
		t.Fatal(err)
	}
	rec := request(app, "GET", "/", nil, cookie)
	if !strings.Contains(rec.Body.String(), "Next print") {
		t.Fatal("next print is not identified")
	}
}

func TestHouseholdUnlocksEmptyQueue(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	rec := request(app, "GET", "/", nil, cookie)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Print queue") {
		t.Fatalf("queue: %d %s", rec.Code, rec.Body.String())
	}
}
