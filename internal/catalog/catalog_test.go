package catalog

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadReaderValidCatalog(t *testing.T) {
	input := `{
		"commands": [
			{
				"id": "test-port",
				"title": "查看端口",
				"description": "查看端口占用",
				"intents": ["端口占用"],
				"platforms": ["linux"],
				"shell": "bash",
				"command": "ss -lntp | grep :{{port}}",
				"risk": "safe",
				"explanation": "列出监听端口",
				"variables": [{"name": "port", "description": "端口", "pattern": "\\d+"}]
			}
		]
	}`

	loaded, err := LoadReader(strings.NewReader(input))
	if err != nil {
		t.Fatalf("LoadReader() error = %v", err)
	}
	if len(loaded.Commands) != 1 {
		t.Fatalf("len(commands) = %d, want 1", len(loaded.Commands))
	}
	if !loaded.Commands[0].SupportsPlatform("linux") {
		t.Fatal("expected command to support linux")
	}
}

func TestLoadReaderRejectsDuplicateIDs(t *testing.T) {
	input := `{
		"commands": [
			{"id": "dup", "title": "A", "intents": ["a"], "platforms": ["all"], "command": "a", "risk": "safe"},
			{"id": "dup", "title": "B", "intents": ["b"], "platforms": ["all"], "command": "b", "risk": "safe"}
		]
	}`

	_, err := LoadReader(strings.NewReader(input))
	if err == nil {
		t.Fatal("LoadReader() expected duplicate ID error")
	}
}

func TestBundledCatalogLoads(t *testing.T) {
	path := filepath.Join("..", "..", "catalog", "commands.json")

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q) error = %v", path, err)
	}
	if len(loaded.Commands) < 30 {
		t.Fatalf("len(commands) = %d, want at least 30", len(loaded.Commands))
	}
}
