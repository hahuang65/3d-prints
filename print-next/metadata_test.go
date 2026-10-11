package printnext

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testMetadata(t *testing.T, handler http.HandlerFunc) *Metadata {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	metadata := NewMetadata()
	metadata.Lookup = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("8.8.8.8")}}, nil
	}
	metadata.Dial = func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	return metadata
}
func TestMetadataRejectsEveryNonPublicAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "192.0.2.1", "198.18.0.1", "::1", "fc00::1", "2001:db8::1"} {
		metadata := NewMetadata()
		metadata.Lookup = func(context.Context, string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP(address)}}, nil
		}
		metadata.Dial = func(context.Context, string, string) (net.Conn, error) {
			t.Errorf("dialed %s", address)
			return nil, context.Canceled
		}
		if _, err := metadata.LookupModel(context.Background(), "http://models.example/clip"); err == nil {
			t.Fatal("non-public address accepted")
		}
	}
}

func TestMetadataRevalidatesRedirects(t *testing.T) {
	metadata := testMetadata(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1/private", http.StatusFound)
	})
	_, err := metadata.LookupModel(context.Background(), "http://models.example/clip")
	if err == nil {
		t.Fatal("private redirect accepted")
	}
}

func TestMetadataResponseLimitAcceptsBoundaryAndRejectsExcess(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		size     int
		accepted bool
	}{
		{name: "at limit", size: metadataLimit, accepted: true},
		{name: "above limit", size: metadataLimit + 1},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			metadata := testMetadata(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write(bytes.Repeat([]byte(" "), testCase.size))
			})
			_, err := metadata.LookupModel(context.Background(), "http://models.example/clip")
			if testCase.accepted && err != nil {
				t.Fatalf("boundary response rejected: %v", err)
			}
			if !testCase.accepted && err == nil {
				t.Fatal("oversized metadata response accepted")
			}
		})
	}
}

func TestMetadataLookupHonorsRequestDeadline(t *testing.T) {
	metadata := testMetadata(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusGatewayTimeout)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err := metadata.LookupModel(ctx, "http://models.example/clip")
	if err == nil || time.Since(started) > time.Second {
		t.Fatalf("metadata request did not stop at deadline: %v", err)
	}
}

func TestPublicModelLinkReceivesHTMLMetadata(t *testing.T) {
	metadata := testMetadata(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head><meta property="og:title" content="Cable &amp; clip"><meta property="og:image" content="/clip.png"></head></html>`))
	})
	model, err := metadata.LookupModel(context.Background(), "http://models.example/clip")
	if err != nil || model.Title != "Cable & clip" || model.Thumbnail != "http://models.example/clip.png" {
		t.Fatalf("model: %+v, %v", model, err)
	}
}
