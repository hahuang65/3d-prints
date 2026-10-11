package printnext

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const printablesQuery = `query SearchModels($query:String!,$limit:Int,$offset:Int){result:searchPrints2(query:$query,printType:print,limit:$limit,offset:$offset,ordering:best_match){items{id name slug user{publicUsername} image{filePath}}}}`

type printablesModel struct {
	ID, Name, Slug string
	User           struct{ PublicUsername string }
	Image          *struct{ FilePath string }
}

func (search *Search) printables(ctx context.Context, query string, offset int) ([]Model, error) {
	payload := map[string]any{"operationName": "SearchModels", "query": printablesQuery, "variables": map[string]any{"query": query, "limit": pageSize, "offset": offset}}
	var response struct {
		Data *struct {
			Result *struct{ Items []printablesModel }
		}
		Errors []any
	}
	if err := search.jsonRequest(ctx, "POST", search.PrintablesURL, payload, &response); err != nil {
		return nil, err
	}
	if response.Data == nil || response.Data.Result == nil || len(response.Errors) > 0 {
		return nil, errors.New("invalid Printables response")
	}
	models := []Model{}
	for _, entry := range response.Data.Result.Items {
		if entry.ID == "" || entry.Name == "" {
			continue
		}
		model := Model{Title: entry.Name, URL: fmt.Sprintf("https://www.printables.com/model/%s-%s", entry.ID, entry.Slug), Creator: entry.User.PublicUsername}
		if entry.Image != nil {
			model.Thumbnail = "https://media.printables.com/" + strings.TrimPrefix(entry.Image.FilePath, "/")
		}
		if normalized, err := Normalize(model); err == nil {
			models = append(models, normalized)
		}
		if len(models) == pageSize {
			break
		}
	}
	return models, nil
}
