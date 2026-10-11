package printnext

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSearchIdentifiesPrintNextToEachProvider(t *testing.T) {
	for _, testCase := range []struct {
		source, response string
	}{
		{"Printables", `{"data":{"result":{"items":[{"id":"34","name":"Cube","slug":"cube"}]}}}`},
		{"Thingiverse", `{"hits":[{"id":34,"name":"Cube"}],"total":1}`},
		{"MakerWorld", `{"hits":[{"id":34,"title":"Cube"}]}`},
	} {
		t.Run(testCase.source, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("User-Agent") != "PrintNext/1.0" {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				_, _ = w.Write([]byte(testCase.response))
			}))
			defer upstream.Close()
			search := NewSearch("test-token")
			search.PrintablesURL = upstream.URL
			search.ThingiverseURL = upstream.URL + "/"
			search.MakerWorldURL = upstream.URL
			group := search.Source(context.Background(), testCase.source, "cube", 0)
			if group.Error != "" || len(group.Models) != 1 {
				t.Fatalf("provider rejected application identity: %+v", group)
			}
		})
	}
}

func TestMalformedPrintablesResponseIsSourceFailure(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"schema changed"}]}`))
	}))
	defer upstream.Close()
	search := NewSearch("")
	search.PrintablesURL = upstream.URL
	group := search.Source(context.Background(), "Printables", "clip", 0)
	if group.Error == "" {
		t.Fatal("bad response accepted")
	}
}

func TestSearchResponseLimitAcceptsBoundaryAndRejectsExcess(t *testing.T) {
	validResponse := []byte(`{"data":{"result":{"items":[]}}}`)
	for _, testCase := range []struct {
		name     string
		size     int
		accepted bool
	}{
		{name: "at limit", size: upstreamLimit, accepted: true},
		{name: "above limit", size: upstreamLimit + 1},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := append(bytes.Clone(validResponse), bytes.Repeat([]byte(" "), testCase.size-len(validResponse))...)
				_, _ = w.Write(body)
			}))
			defer upstream.Close()
			search := NewSearch("")
			search.PrintablesURL = upstream.URL
			group := search.Source(context.Background(), "Printables", "clip", 0)
			if testCase.accepted && group.Error != "" {
				t.Fatalf("boundary response rejected: %s", group.Error)
			}
			if !testCase.accepted && group.Error == "" {
				t.Fatal("oversized search response accepted")
			}
		})
	}
}

func TestSearchHonorsBoundedClientTimeout(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusGatewayTimeout)
	}))
	defer upstream.Close()
	search := NewSearch("")
	search.Client = &http.Client{Timeout: 25 * time.Millisecond}
	search.PrintablesURL = upstream.URL
	started := time.Now()
	group := search.Source(context.Background(), "Printables", "clip", 0)
	if group.Error == "" || time.Since(started) > time.Second {
		t.Fatalf("search request did not stop at client timeout: %+v", group)
	}
}

func TestThingiverseSearchUsesConfiguredToken(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`[{"id":12,"name":"Dragon","public_url":"https://www.thingiverse.com/thing:12","thumbnail":"https://cdn.thingiverse.com/dragon.png","creator":{"name":"Maker"}}]`))
	}))
	defer upstream.Close()
	search := NewSearch("test-token")
	search.ThingiverseURL = upstream.URL + "/"
	group := search.Source(context.Background(), "Thingiverse", "dragon", 0)
	if group.Error != "" || len(group.Models) != 1 || group.Models[0].Source != "Thingiverse" {
		t.Fatalf("group: %+v", group)
	}
}

func TestMissingThingiverseTokenFailsOnlyThatSource(t *testing.T) {
	search := NewSearch("")
	group := search.Source(context.Background(), "Thingiverse", "clip", 0)
	if group.Error == "" || len(group.Models) != 0 {
		t.Fatal("missing token accepted")
	}
}

func TestMakerWorldBlockingPreservesExternalSearchQuery(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer upstream.Close()
	search := NewSearch("")
	search.MakerWorldURL = upstream.URL
	group := search.Source(context.Background(), "MakerWorld", "cable clip & bin", 0)
	if group.Error == "" || group.Fallback != "https://makerworld.com/en/search/models?keyword=cable+clip+%26+bin" {
		t.Fatalf("group: %+v", group)
	}
}

func TestMakerWorldResultsRetainProfileLinks(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"hits":[{"id":12,"title":"Bin","cover":"https://makerworld.bblmw.com/bin.png","pageUrl":"https://makerworld.com/en/models/12-bin#profileId-4"}],"total":1}`))
	}))
	defer upstream.Close()
	search := NewSearch("")
	search.MakerWorldURL = upstream.URL
	group := search.Source(context.Background(), "MakerWorld", "bin", 0)
	if group.Error != "" || len(group.Models) != 1 || group.Models[0].Identity != "MakerWorld:12:4" {
		t.Fatalf("group: %+v", group)
	}
}

func TestGroupedSearchStartsSourcesConcurrentlyAndIsolatesFailures(t *testing.T) {
	var started atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started.Add(1)
		deadline := time.Now().Add(time.Second)
		for started.Load() < 3 && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		w.WriteHeader(503)
	}))
	defer upstream.Close()
	search := NewSearch("test-token")
	search.PrintablesURL = upstream.URL
	search.ThingiverseURL = upstream.URL + "/"
	search.MakerWorldURL = upstream.URL
	before := time.Now()
	groups := search.Groups(context.Background(), "clip")
	if len(groups) != 3 || time.Since(before) > 500*time.Millisecond {
		t.Fatal("search was not concurrent")
	}
	for _, group := range groups {
		if group.Error == "" {
			t.Fatal("failure omitted")
		}
	}
}

func TestPrintablesExpansionCarriesOnlyItsNextOffset(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ Variables struct{ Offset int } }
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		entries := []map[string]string{}
		for index := range pageSize {
			entries = append(entries, map[string]string{"id": fmt.Sprint(payload.Variables.Offset + index + 1), "name": "Clip", "slug": "clip"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"result": map[string]any{"items": entries}}})
	}))
	defer upstream.Close()
	search := NewSearch("")
	search.PrintablesURL = upstream.URL
	first := search.Source(context.Background(), "Printables", "clip", 0)
	next := search.Source(context.Background(), "Printables", "clip", first.Next)
	if !first.HasMore || next.Models[0].Identity == first.Models[0].Identity {
		t.Fatal("pagination repeated page")
	}
}

func TestPrintablesSearchReturnsQueueableModels(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"result":{"items":[{"id":"34","name":"Cable clip","slug":"cable-clip","user":{"publicUsername":"Maker"},"image":{"filePath":"media/clip.png"}}]}}}`))
	}))
	defer upstream.Close()
	search := NewSearch("")
	search.PrintablesURL = upstream.URL
	group := search.Source(context.Background(), "Printables", "clip", 0)
	if group.Error != "" || len(group.Models) != 1 || group.Models[0].Title != "Cable clip" {
		t.Fatalf("group: %+v", group)
	}
	app := testApp(t)
	if _, _, err := app.Planning.Add(group.Models[0]); err != nil {
		t.Fatal(err)
	}
}
