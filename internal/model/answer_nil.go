package model

func NormalizeAnswers(answers map[string]any) map[string]any {
	if answers == nil {
		return map[string]any{}
	}
	return answers
}
