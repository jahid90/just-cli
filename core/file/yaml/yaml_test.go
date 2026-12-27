package yaml

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseYamlValidAndInvalid(t *testing.T) {
	type sample struct {
		Version string            `yaml:"version"`
		Vars    map[string]string `yaml:"variables"`
	}

	var got sample
	raw := []byte("version: \"6\"\nvariables:\n  env: prod\n")
	if err := ParseYaml(raw, &got); err != nil {
		t.Fatalf("unexpected ParseYaml error: %v", err)
	}
	if got.Version != "6" || got.Vars["env"] != "prod" {
		t.Fatalf("unexpected parsed result: %+v", got)
	}

	var bad sample
	if err := ParseYaml([]byte("version: [unterminated"), &bad); err == nil {
		t.Fatal("expected ParseYaml error for malformed YAML")
	}
}

func TestParseYamlFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.yaml")
	if err := os.WriteFile(path, []byte("version: \"5\"\n"), 0600); err != nil {
		t.Fatalf("failed to write temp yaml: %v", err)
	}

	var got struct {
		Version string `yaml:"version"`
	}
	if err := ParseYamlFromFile(path, &got); err != nil {
		t.Fatalf("unexpected ParseYamlFromFile error: %v", err)
	}
	if got.Version != "5" {
		t.Fatalf("expected version 5, got %q", got.Version)
	}
}
