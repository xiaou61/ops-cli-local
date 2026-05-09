package assistant

import (
	"testing"

	"ops-cli/internal/catalog"
)

func TestSuggestMatchesIntentAndRendersPort(t *testing.T) {
	assistant := New(catalog.Catalog{
		Commands: []catalog.Command{
			{
				ID:        "linux-port",
				Title:     "查看端口占用",
				Intents:   []string{"查看端口", "端口占用"},
				Platforms: []string{"linux"},
				Command:   "ss -lntp | grep ':{{port}} '",
				Risk:      catalog.RiskSafe,
				Variables: []catalog.Variable{{Name: "port", Pattern: `\b\d{1,5}\b`}},
			},
		},
	})

	suggestion, ok := assistant.Suggest("查看 8080 端口占用", "linux")
	if !ok {
		t.Fatal("Suggest() ok = false, want true")
	}
	if suggestion.Command != "ss -lntp | grep ':8080 '" {
		t.Fatalf("Command = %q", suggestion.Command)
	}
	if len(suggestion.Missing) != 0 {
		t.Fatalf("Missing = %v, want empty", suggestion.Missing)
	}
}

func TestSuggestReportsMissingVariables(t *testing.T) {
	assistant := New(catalog.Catalog{
		Commands: []catalog.Command{
			{
				ID:        "linux-port",
				Title:     "查看端口占用",
				Intents:   []string{"查看端口", "端口占用"},
				Platforms: []string{"linux"},
				Command:   "ss -lntp | grep ':{{port}} '",
				Risk:      catalog.RiskSafe,
				Variables: []catalog.Variable{{Name: "port", Pattern: `\b\d{1,5}\b`}},
			},
		},
	})

	suggestion, ok := assistant.Suggest("查看端口占用", "linux")
	if !ok {
		t.Fatal("Suggest() ok = false, want true")
	}
	if len(suggestion.Missing) != 1 || suggestion.Missing[0] != "port" {
		t.Fatalf("Missing = %v, want [port]", suggestion.Missing)
	}
}
