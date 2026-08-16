package model

func NormalizeListValue(value any) ([]any, bool) {
	switch v := value.(type) {
	case []any:
		return v, true
	case []string:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = item
		}
		return out, true
	default:
		return nil, false
	}
}

func NormalizeAnswers(answers map[string]any) map[string]any {
	if answers == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(answers))
	for key, value := range answers {
		if normalized, ok := NormalizeListValue(value); ok {
			out[key] = normalized
		} else {
			out[key] = value
		}
	}
	return out
}
