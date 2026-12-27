package just

import (
	"path/filepath"
	"testing"

	"github.com/jahid90/just/core/file/yaml"
	v6 "github.com/jahid90/just/core/just/v6"
)

func TestGetApiSupportedAndUnsupportedVersions(t *testing.T) {
	ctx := GetApiContext()

	cases := []struct {
		file    string
		version string
	}{
		{"just.v1.json", "1"},
		{"just.v2.json", "2"},
		{"just.v3.json", "3"},
		{"just.v4.json", "4"},
		{"just.v5.yaml", "5"},
		{"just.v6.yaml", "6"},
	}

	for _, tc := range cases {
		api, err := GetApi(filepath.Join("..", "..", "testdata", tc.file), ctx)
		if err != nil {
			t.Fatalf("%s: unexpected GetApi error: %v", tc.file, err)
		}
		if got := api.Version(); got != tc.version {
			t.Fatalf("%s: expected version %q, got %q", tc.file, tc.version, got)
		}
	}

	if _, err := GetApi(filepath.Join("..", "..", "testdata", "just.v7.yaml"), ctx); err == nil {
		t.Fatal("expected error for unsupported v7 config")
	}
}

func TestV6ApiFormatAndShowCommand(t *testing.T) {
	api, err := GetApi(filepath.Join("..", "..", "testdata", "just.v6.yaml"), GetApiContext())
	if err != nil {
		t.Fatalf("unexpected GetApi error: %v", err)
	}

	if _, err := api.Format("json"); err != nil {
		t.Fatalf("expected json Format to succeed: %v", err)
	}
	formattedYaml, err := api.Format("yaml")
	if err != nil {
		t.Fatalf("expected yaml Format to succeed: %v", err)
	}
	var roundTrip v6.Just
	if err := yaml.ParseYaml(formattedYaml, &roundTrip); err != nil {
		t.Fatalf("expected formatted yaml to unmarshal cleanly: %v", err)
	}
	if roundTrip.Version != "6" {
		t.Fatalf("expected round-tripped version %q, got %q", "6", roundTrip.Version)
	}
	if len(roundTrip.Commands) == 0 {
		t.Fatal("expected round-tripped v6 config to preserve commands")
	}
	if _, err := api.Format("toml"); err == nil {
		t.Fatal("expected error for unsupported format")
	}

	if _, err := api.ShowCommand("does-not-exist"); err == nil {
		t.Fatal("expected error for missing alias")
	}
}
