package assistant

import (
	"fmt"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"ops-cli/internal/catalog"
)

type Assistant struct {
	catalog catalog.Catalog
}

type Suggestion struct {
	Entry    catalog.Command
	Command  string
	Values   map[string]string
	Missing  []string
	Score    int
	Platform string
}

func New(catalog catalog.Catalog) Assistant {
	return Assistant{catalog: catalog}
}

func (a Assistant) Suggest(query string, platform string) (Suggestion, bool) {
	query = strings.TrimSpace(query)
	if query == "" {
		return Suggestion{}, false
	}

	if platform == "" {
		platform = runtime.GOOS
	}
	platform = catalog.NormalizePlatform(platform)

	var suggestions []Suggestion
	for _, entry := range a.catalog.Commands {
		if !entry.SupportsPlatform(platform) {
			continue
		}

		score := scoreEntry(entry, query)
		if score <= 0 {
			continue
		}

		values := extractVariables(entry, query)
		rendered, missing := Render(entry.Command, values)
		score += len(values) * 5

		suggestions = append(suggestions, Suggestion{
			Entry:    entry,
			Command:  rendered,
			Values:   values,
			Missing:  missing,
			Score:    score,
			Platform: platform,
		})
	}

	if len(suggestions) == 0 {
		return Suggestion{}, false
	}

	sort.SliceStable(suggestions, func(i, j int) bool {
		return suggestions[i].Score > suggestions[j].Score
	})

	return suggestions[0], true
}

func Render(template string, values map[string]string) (string, []string) {
	missingSet := map[string]struct{}{}
	placeholder := regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_-]+)\s*\}\}`)

	rendered := placeholder.ReplaceAllStringFunc(template, func(match string) string {
		parts := placeholder.FindStringSubmatch(match)
		name := parts[1]
		if value, ok := values[name]; ok && value != "" {
			return value
		}
		missingSet[name] = struct{}{}
		return match
	})

	missing := make([]string, 0, len(missingSet))
	for name := range missingSet {
		missing = append(missing, name)
	}
	sort.Strings(missing)

	return rendered, missing
}

func scoreEntry(entry catalog.Command, query string) int {
	normalizedQuery := normalize(query)
	score := 0

	for _, intent := range entry.Intents {
		normalizedIntent := normalize(intent)
		if normalizedIntent == "" {
			continue
		}
		if strings.Contains(normalizedQuery, normalizedIntent) {
			score += 30
			continue
		}
		if strings.Contains(normalizedIntent, normalizedQuery) {
			score += 15
		}
	}

	for _, token := range splitTokens(normalizedQuery) {
		if token == "" {
			continue
		}
		if strings.Contains(normalize(entry.Title), token) {
			score += 3
		}
		if strings.Contains(normalize(entry.Description), token) {
			score += 2
		}
	}

	return score
}

func extractVariables(entry catalog.Command, query string) map[string]string {
	values := map[string]string{}
	for _, variable := range entry.Variables {
		pattern := variable.Pattern
		if strings.TrimSpace(pattern) == "" && variable.Name == "port" {
			pattern = `\b\d{1,5}\b`
		}
		if strings.TrimSpace(pattern) == "" {
			continue
		}

		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		value := re.FindString(query)
		if value != "" {
			values[variable.Name] = value
		}
	}
	return values
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "：", ":")
	value = strings.ReplaceAll(value, "，", ",")
	return value
}

func splitTokens(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == ',' || r == ':' || r == ';' || r == '，' || r == '：'
	})
}

func MissingVariableMessage(missing []string) string {
	if len(missing) == 0 {
		return ""
	}
	return fmt.Sprintf("缺少参数: %s", strings.Join(missing, ", "))
}
