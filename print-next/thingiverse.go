package printnext

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
)

func (search *Search) thingiverse(ctx context.Context, query string, offset int) ([]Model, error) {
	if search.Token == "" {
		return nil, errors.New("thingiverse token is missing")
	}
	address := search.ThingiverseURL + url.PathEscape(query) + "?" + url.Values{"per_page": {fmt.Sprint(pageSize)}, "page": {fmt.Sprint(offset/pageSize + 1)}, "sort": {"relevant"}}.Encode()
	var response json.RawMessage
	if err := search.jsonRequest(ctx, "GET", address, nil, &response); err != nil {
		return nil, err
	}
	var entries []struct {
		ID        int64
		Name      string
		Thumbnail string
		Creator   struct{ Name string }
	}
	if err := json.Unmarshal(response, &entries); err != nil {
		var envelope struct{ Hits json.RawMessage }
		if err = json.Unmarshal(response, &envelope); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(envelope.Hits, &entries); err != nil {
			return nil, err
		}
	}
	models := []Model{}
	for _, entry := range entries {
		if entry.Name == "" || entry.ID <= 0 {
			continue
		}
		model := Model{URL: fmt.Sprintf("https://www.thingiverse.com/thing:%d", entry.ID), Title: entry.Name, Creator: entry.Creator.Name, Thumbnail: entry.Thumbnail}
		if normalized, err := Normalize(model); err == nil {
			models = append(models, normalized)
		}
		if len(models) == pageSize {
			break
		}
	}
	return models, nil
}
