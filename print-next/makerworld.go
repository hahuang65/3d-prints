package printnext

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
)

func (search *Search) makerworld(ctx context.Context, query string, offset int) ([]Model, error) {
	values := url.Values{"keyword": {query}, "limit": {fmt.Sprint(pageSize)}, "offset": {fmt.Sprint(offset)}, "orderBy": {"score"}, "entrance": {"search"}, "designType": {"0"}}
	var response struct {
		Hits *[]struct {
			ID                                     json.Number
			Title, TitleTranslated, Cover, PageURL string
			Creator                                struct{ Name string } `json:"designCreator"`
		}
	}
	if err := search.jsonRequest(ctx, "GET", search.MakerWorldURL+"?"+values.Encode(), nil, &response); err != nil {
		return nil, err
	}
	if response.Hits == nil {
		return nil, errors.New("invalid MakerWorld response")
	}
	models := []Model{}
	for _, entry := range *response.Hits {
		id, err := entry.ID.Int64()
		if err != nil || id <= 0 {
			continue
		}
		link := fmt.Sprintf("https://makerworld.com/en/models/%d", id)
		if entry.PageURL != "" {
			parsed, err := url.Parse(entry.PageURL)
			if err == nil && parsed.Hostname() == "makerworld.com" {
				link = parsed.String()
			}
		}
		title := entry.Title
		if entry.TitleTranslated != "" {
			title = entry.TitleTranslated
		}
		if title == "" {
			continue
		}
		model := Model{URL: link, Title: title, Thumbnail: entry.Cover, Creator: entry.Creator.Name}
		if normalized, err := Normalize(model); err == nil {
			models = append(models, normalized)
		}
		if len(models) == pageSize {
			break
		}
	}
	return models, nil
}
