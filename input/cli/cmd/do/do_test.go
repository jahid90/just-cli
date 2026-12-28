package do

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleV6Path() string {
	return filepath.Join("..", "..", "..", "..", "testdata", "just.v6.yaml")
}

func TestDoNoArgsShowsHelp(t *testing.T) {
	var buf bytes.Buffer
	cmd := Cmd()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"do"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "do") || !strings.Contains(out, "--config-file") {
		t.Fatalf("expected help output containing do and --config-file, got:\n%s", out)
	}
}

func TestDoOutputFlag(t *testing.T) {
	var buf bytes.Buffer
	cmd := Cmd()
	cmd.Writer = &buf

	err := cmd.Run(context.Background(), []string{"do", "--config-file", sampleV6Path(), "--output", "json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("expected valid JSON output, got error %v for:\n%s", err, buf.String())
	}
	if parsed.Version != "6" {
		t.Fatalf("expected version %q, got %q", "6", parsed.Version)
	}

	cmdErr := Cmd()
	cmdErr.Writer = &bytes.Buffer{}
	if err := cmdErr.Run(context.Background(), []string{"do", "--config-file", sampleV6Path(), "--output", "toml"}); err == nil {
		t.Fatal("expected error for unsupported output format")
	}
}

func TestDoCommandFlag(t *testing.T) {
	var buf bytes.Buffer
	cmd := Cmd()
	cmd.Writer = &buf

	err := cmd.Run(context.Background(), []string{"do", "--config-file", sampleV6Path(), "--command", "build"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "webpack-cli") {
		t.Fatalf("expected command output to contain webpack-cli, got %q", buf.String())
	}

	cmdErr := Cmd()
	cmdErr.Writer = &bytes.Buffer{}
	if err := cmdErr.Run(context.Background(), []string{"do", "--config-file", sampleV6Path(), "--command", "missing-alias"}); err == nil {
		t.Fatal("expected error for missing alias")
	}
}

func TestDoListAndShortFlags(t *testing.T) {
	for _, flag := range []string{"--list", "--short"} {
		cmd := Cmd()
		cmd.Writer = &bytes.Buffer{}
		if err := cmd.Run(context.Background(), []string{"do", "--config-file", sampleV6Path(), flag}); err != nil {
			t.Fatalf("%s: unexpected error: %v", flag, err)
		}
	}
}

func TestConfigFileFallback(t *testing.T) {
	emptyDir := t.TempDir()
	t.Chdir(emptyDir)

	cmdMissing := Cmd()
	cmdMissing.Writer = &bytes.Buffer{}
	err := cmdMissing.Run(context.Background(), []string{"do", "--output", "json"})
	if err == nil || !strings.Contains(err.Error(), "no config file was found") {
		t.Fatalf("expected missing config error, got %v", err)
	}

	jsonDir := t.TempDir()
	t.Chdir(jsonDir)
	if err := os.WriteFile(filepath.Join(jsonDir, "just.json"), []byte(`{"version":"1","commands":{"greet":"echo hi"}}`), 0600); err != nil {
		t.Fatalf("failed to write just.json: %v", err)
	}
	var jsonBuf bytes.Buffer
	cmdJSON := Cmd()
	cmdJSON.Writer = &jsonBuf
	if err := cmdJSON.Run(context.Background(), []string{"do", "--command", "greet"}); err != nil {
		t.Fatalf("unexpected error with just.json fallback: %v", err)
	}
	if got := strings.TrimSpace(jsonBuf.String()); got != "echo hi" {
		t.Fatalf("expected %q, got %q", "echo hi", got)
	}

	yamlDir := t.TempDir()
	t.Chdir(yamlDir)
	yamlCfg := "version: \"6\"\ncommands:\n  greet:\n    description: greet\n    steps:\n      - name: say hi\n        run: echo from-yaml\n"
	if err := os.WriteFile(filepath.Join(yamlDir, "just.yaml"), []byte(yamlCfg), 0600); err != nil {
		t.Fatalf("failed to write just.yaml: %v", err)
	}
	var yamlBuf bytes.Buffer
	cmdYAML := Cmd()
	cmdYAML.Writer = &yamlBuf
	if err := cmdYAML.Run(context.Background(), []string{"do", "--command", "greet"}); err != nil {
		t.Fatalf("unexpected error with just.yaml fallback: %v", err)
	}
	if got := strings.TrimSpace(yamlBuf.String()); got != "echo from-yaml" {
		t.Fatalf("expected %q, got %q", "echo from-yaml", got)
	}
}

func TestDoExecuteAndSkipFailures(t *testing.T) {
	dir := t.TempDir()
	okMarker := filepath.Join(dir, "ok.ran")
	failMarker := filepath.Join(dir, "fail-after.ran")
	skipMarker := filepath.Join(dir, "skip-after.ran")

	cfgPath := filepath.Join(dir, "just.yaml")
	cfg := strings.Join([]string{
		`version: "6"`,
		`commands:`,
		`  ok:`,
		`    description: simple command`,
		`    steps:`,
		`      - name: create ok marker`,
		`        run: touch ` + okMarker,
		`  flaky-fail:`,
		`    description: failing step followed by marker without skip`,
		`    steps:`,
		`      - name: fail`,
		`        run: "false"`,
		`      - name: after`,
		`        run: touch ` + failMarker,
		`  flaky-skip:`,
		`    description: failing step followed by marker with skip`,
		`    steps:`,
		`      - name: fail`,
		`        run: "false"`,
		`      - name: after`,
		`        run: touch ` + skipMarker,
	}, "\n") + "\n"
	if err := os.WriteFile(cfgPath, []byte(cfg), 0600); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	cmdOk := Cmd()
	cmdOk.Writer = &bytes.Buffer{}
	if err := cmdOk.Run(context.Background(), []string{"do", "--config-file", cfgPath, "ok"}); err != nil {
		t.Fatalf("expected ok alias to succeed, got %v", err)
	}
	if _, err := os.Stat(okMarker); err != nil {
		t.Fatalf("expected ok marker file to exist: %v", err)
	}

	cmdFail := Cmd()
	cmdFail.Writer = &bytes.Buffer{}
	if err := cmdFail.Run(context.Background(), []string{"do", "--config-file", cfgPath, "flaky-fail"}); err != nil {
		t.Fatalf("unexpected error from flaky-fail: %v", err)
	}
	if _, err := os.Stat(failMarker); !os.IsNotExist(err) {
		t.Fatalf("expected step after failure not to run without -k, stat err: %v", err)
	}

	cmdSkip := Cmd()
	cmdSkip.Writer = &bytes.Buffer{}
	if err := cmdSkip.Run(context.Background(), []string{"do", "--config-file", cfgPath, "-k", "flaky-skip"}); err != nil {
		t.Fatalf("expected flaky-skip alias to succeed with -k, got %v", err)
	}
	if _, err := os.Stat(skipMarker); err != nil {
		t.Fatalf("expected step after failure to run with -k: %v", err)
	}
}
