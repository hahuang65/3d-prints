package printnext

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const pageSize = 12
const upstreamLimit = 2 << 20
const sourceTimeout = 8 * time.Second
const searchUserAgent = "PrintNext/1.0"

type Group struct {
	Source, Error, Fallback string
	Models                  []Model
	Next                    int
	HasMore                 bool
}
type Search struct {
	Metadata                                            *Metadata
	Client                                              *http.Client
	PrintablesURL, ThingiverseURL, MakerWorldURL, Token string
}

func NewSearch(token string) *Search {
	transport := &http.Transport{DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext, TLSHandshakeTimeout: 3 * time.Second, ResponseHeaderTimeout: 5 * time.Second}
	return &Search{Metadata: NewMetadata(), Client: &http.Client{Timeout: sourceTimeout, Transport: transport}, Token: token, PrintablesURL: "https://api.printables.com/graphql/", ThingiverseURL: "https://api.thingiverse.com/search/", MakerWorldURL: "https://api.bambulab.com/v1/search-service/select/design2"}
}
func (search *Search) Groups(ctx context.Context, query string) []Group {
	sources := []string{"MakerWorld", "Printables", "Thingiverse"}
	groups := make([]Group, len(sources))
	ctx, cancel := context.WithTimeout(ctx, sourceTimeout)
	defer cancel()
	var workers sync.WaitGroup
	for index, source := range sources {
		workers.Go(func() { groups[index] = search.Source(ctx, source, query, 0) })
	}
	workers.Wait()
	return groups
}

func (search *Search) Source(ctx context.Context, source, query string, offset int) Group {
	group := Group{Source: source, Models: []Model{}}
	if source == "MakerWorld" {
		group.Fallback = "https://makerworld.com/en/search/models?" + url.Values{"keyword": {query}}.Encode()
	}
	ctx, cancel := context.WithTimeout(ctx, sourceTimeout)
	defer cancel()
	var err error
	switch source {
	case "MakerWorld":
		group.Models, err = search.makerworld(ctx, query, offset)
	case "Thingiverse":
		group.Models, err = search.thingiverse(ctx, query, offset)
	case "Printables":
		group.Models, err = search.printables(ctx, query, offset)
	default:
		err = errors.New("unsupported source")
	}
	if err != nil {
		group.Error = source + " is unavailable. Try again later."
		return group
	}
	group.HasMore = len(group.Models) == pageSize
	group.Next = offset + pageSize
	return group
}
func (search *Search) jsonRequest(ctx context.Context, method, address string, payload any, target any) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", searchUserAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if strings.HasPrefix(address, search.ThingiverseURL) && search.Token != "" {
		req.Header.Set("Authorization", "Bearer "+search.Token)
	}
	response, err := search.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return errors.New("source rejected request")
	}
	limited, err := io.ReadAll(io.LimitReader(response.Body, upstreamLimit+1))
	if err != nil {
		return err
	}
	if len(limited) > upstreamLimit {
		return errors.New("source response too large")
	}
	return json.Unmarshal(limited, target)
}
