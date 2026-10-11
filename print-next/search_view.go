package printnext

func canSearchContinue(groups []Group) bool {
	for _, group := range groups {
		if group.HasMore && group.Next <= maxSearchOffset {
			return true
		}
	}
	return false
}

func searchNotice(groups []Group, modelCount int) (message, fallback string) {
	failed := 0
	for _, group := range groups {
		if group.Error == "" {
			continue
		}
		failed++
		if group.Source == "MakerWorld" {
			fallback = group.Fallback
		}
	}
	switch {
	case failed == len(groups) && failed > 0:
		message = "Search is unavailable. Try again or add a model link."
	case failed > 0:
		message = "Some model sources are unavailable. Try again or use the available results."
	case modelCount == 0:
		message = "No models found. Try fewer words or add a model link."
	}
	return message, fallback
}

func interleavedModels(groups []Group) []Model {
	models := []Model{}
	for index := 0; ; index++ {
		added := false
		for _, group := range groups {
			if index < len(group.Models) {
				models = append(models, group.Models[index])
				added = true
			}
		}
		if !added {
			return models
		}
	}
}
