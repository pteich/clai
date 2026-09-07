package ai

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Response struct {
	Command     string `json:"command"`
	Explanation string `json:"explanation"`
}

func parseResponse(content string) (Response, error) {
	var res Response

	content = strings.TrimSpace(content)
	if content == "" {
		return res, fmt.Errorf("empty response from AI")
	}

	if err := json.Unmarshal([]byte(content), &res); err == nil {
		return res, nil
	}

	if extracted := extractJSONObject(content); extracted != "" {
		if err := json.Unmarshal([]byte(extracted), &res); err == nil {
			return res, nil
		}
	}

	return res, fmt.Errorf("failed to parse AI response: '%s'", content)
}

func extractJSONObject(s string) string {
	var b strings.Builder
	depth := 0
	inString := false
	escaped := false

	for _, r := range s {
		if escaped {
			escaped = false
		} else if inString && r == '\\' {
			escaped = true
		} else if r == '"' {
			inString = !inString
		} else if !inString && r == '{' {
			depth++
		} else if !inString && r == '}' && depth > 0 {
			depth--
			if depth == 0 {
				b.WriteRune(r)
				return b.String()
			}
		}

		if depth > 0 {
			b.WriteRune(r)
		}
	}

	return ""
}
