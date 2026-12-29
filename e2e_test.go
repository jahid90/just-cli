package main_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testBinary string

func TestMain(m *testing.M) {
	tmpDir, err := os.MkdirTemp("", "just-e2e-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create temp dir: %v\n", err)
		os.Exit(1)
	}
	testBinary = filepath.Join(tmpDir, "just")
	build := exec.Command("go", "build", "-ldflags", "-X main.GitCommit=e2e-test", "-o", testBinary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to build just binary: %v\n%s\n", err, out)
		os.RemoveAll(tmpDir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(tmpDir)
	os.Exit(code)
}

func runJust(t *testing.T, dir string, overrides map[string]string, unset []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Dir = dir

	drop := make(map[string]bool, len(unset))
	for _, k := range unset {
		drop[k] = true
	}
	for k := range overrides {
		drop[k] = true
	}
	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if !drop[key] {
			env = append(env, kv)
		}
	}
	for k, v := range overrides {
		env = append(env, k+"="+v)
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("failed to execute binary: %v", err)
		}
		exitCode = exitErr.ExitCode()
	}
	return stdout.String(), stderr.String(), exitCode
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func setupFakeTool(t *testing.T) string {
	t.Helper()
	binDir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", binDir, err)
	}
	script := "#!/bin/sh\nif [ \"$1\" = \"fail\" ]; then\n  exit 1\nfi\nprintf '%s\\n' \"$*\" >> \"$TRACE_FILE\"\n"
	writeFile(t, filepath.Join(binDir, "fake-tool"), script, 0o755)
	return binDir
}

func TestE2EMetadataAndHello(t *testing.T) {
	dir := t.TempDir()

	stdout, stderr, code := runJust(t, dir, nil, nil)
	if code != 0 {
		t.Fatalf("help exited %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"just", "do", "hello", "--config-file"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("help missing %q:\n%s", want, stdout)
		}
	}

	stdout, stderr, code = runJust(t, dir, nil, nil, "--version")
	if code != 0 || !strings.Contains(stdout, "1.0.0 - e2e-test") {
		t.Fatalf("version failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stdout, stderr, code = runJust(t, dir, map[string]string{"USER": "e2euser"}, nil, "hello")
	if code != 0 || stdout != "Hello, e2euser!\n" {
		t.Fatalf("hello with USER failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stdout, stderr, code = runJust(t, dir, nil, []string{"USER"}, "hello")
	if code != 0 || stdout != "Hello Stranger!\n" {
		t.Fatalf("hello without USER failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestE2EDiscoveryAndInspection(t *testing.T) {
	yamlDir := t.TempDir()
	yamlCfg := strings.Join([]string{
		`version: "6"`,
		`commands:`,
		`  greet:`,
		`    description: Print greeting`,
		`    steps:`,
		`      - name: say hi`,
		`        run: echo hi`,
	}, "\n") + "\n"
	writeFile(t, filepath.Join(yamlDir, "just.yaml"), yamlCfg, 0o600)

	for _, flag := range []string{"--list", "--short"} {
		stdout, stderr, code := runJust(t, yamlDir, nil, nil, flag)
		if code != 0 || !strings.Contains(stdout, "greet") {
			t.Fatalf("%s failed: code=%d stdout=%q stderr=%q", flag, code, stdout, stderr)
		}
	}

	stdout, stderr, code := runJust(t, yamlDir, nil, nil, "--output", "json")
	if code != 0 {
		t.Fatalf("--output json exited %d, stderr=%s", code, stderr)
	}
	var parsed struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil || parsed.Version != "6" {
		t.Fatalf("unexpected json output %q (err=%v)", stdout, err)
	}

	stdout, stderr, code = runJust(t, yamlDir, nil, nil, "--output", "yaml")
	if code != 0 || !strings.Contains(stdout, "version: \"6\"") {
		t.Fatalf("--output yaml failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	cfgPath := filepath.Join(yamlDir, "just.yaml")
	for _, args := range [][]string{
		{"--command", "greet"},
		{"--config-file", cfgPath, "do", "--command", "greet"},
		{"do", "--config-file", cfgPath, "--command", "greet"},
	} {
		stdout, stderr, code = runJust(t, yamlDir, nil, nil, args...)
		if code != 0 || strings.TrimSpace(stdout) != "echo hi" {
			t.Fatalf("args %v failed: code=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}

	jsonDir := t.TempDir()
	marker := filepath.Join(jsonDir, "v1.ran")
	jsonCfg := fmt.Sprintf(`{"version":"1","commands":{"greet":"echo v1","mark":"printf ok > '%s'","fail":"false"}}`, marker)
	writeFile(t, filepath.Join(jsonDir, "just.json"), jsonCfg, 0o600)

	stdout, stderr, code = runJust(t, jsonDir, nil, nil, "--command", "greet")
	if code != 0 || strings.TrimSpace(stdout) != "echo v1" {
		t.Fatalf("v1 fallback --command failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, stderr, code = runJust(t, jsonDir, nil, nil, "mark"); code != 0 {
		t.Fatalf("v1 execute mark failed: code=%d stderr=%s", code, stderr)
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "ok" {
		t.Fatalf("v1 marker mismatch: data=%q err=%v", data, err)
	}
	if _, _, code = runJust(t, jsonDir, nil, nil, "fail"); code == 0 {
		t.Fatal("expected v1 failing command to exit non-zero")
	}
}

func TestE2EStatefulExecutionAndSkipFailures(t *testing.T) {
	binDir := setupFakeTool(t)
	dir := t.TempDir()
	traceFile := filepath.Join(dir, "trace.log")
	failMarker := filepath.Join(dir, "fail-after.ran")
	skipMarker := filepath.Join(dir, "skip-after.ran")

	cfgPath := filepath.Join(dir, "just.yaml")
	cfg := strings.Join([]string{
		`version: "6"`,
		`variables:`,
		`  target: alpha-42`,
		`commands:`,
		`  prepare:`,
		`    steps:`,
		`      - name: prep`,
		`        run: fake-tool prepare`,
		`  deploy:`,
		`    needs: [prepare]`,
		`    steps:`,
		`      - uses: action/noop@v1`,
		`      - name: run deploy`,
		`        run: fake-tool deploy {{.target}}`,
		`      - name: record env`,
		`        env: ["DEPLOY_ENV=prod"]`,
		fmt.Sprintf(`        run: printf 'env=%%s\n' "$DEPLOY_ENV" >> '%s'`, traceFile),
		`  flaky-fail:`,
		`    steps:`,
		`      - run: fake-tool fail`,
		fmt.Sprintf(`      - run: printf ok > '%s'`, failMarker),
		`  flaky-skip:`,
		`    steps:`,
		`      - run: fake-tool fail`,
		fmt.Sprintf(`      - run: printf ok > '%s'`, skipMarker),
	}, "\n") + "\n"
	writeFile(t, cfgPath, cfg, 0o600)

	env := map[string]string{
		"PATH":       binDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"TRACE_FILE": traceFile,
	}

	_, stderr, code := runJust(t, dir, env, nil, "--config-file", cfgPath, "deploy")
	if code != 0 {
		t.Fatalf("deploy exited %d, stderr=%s", code, stderr)
	}
	if !strings.Contains(stderr, "uses") {
		t.Fatalf("expected stderr warning for skipped uses step, got %q", stderr)
	}
	data, err := os.ReadFile(traceFile)
	if err != nil {
		t.Fatalf("read trace: %v", err)
	}
	want := "prepare\ndeploy alpha-42\nenv=prod\n"
	if string(data) != want {
		t.Fatalf("trace mismatch:\ngot:  %q\nwant: %q", string(data), want)
	}

	if _, stderr, code = runJust(t, dir, env, nil, "--config-file", cfgPath, "flaky-fail"); code != 0 {
		t.Fatalf("flaky-fail exited %d, stderr=%s", code, stderr)
	}
	if _, err := os.Stat(failMarker); !os.IsNotExist(err) {
		t.Fatalf("expected fail-fast without -k, stat err=%v", err)
	}

	if _, stderr, code = runJust(t, dir, env, nil, "--config-file", cfgPath, "-k", "flaky-skip"); code != 0 {
		t.Fatalf("flaky-skip exited %d, stderr=%s", code, stderr)
	}
	if _, err := os.Stat(skipMarker); err != nil {
		t.Fatalf("expected step after failure to run with -k: %v", err)
	}
}

func TestE2EErrorPaths(t *testing.T) {
	dir := t.TempDir()
	v7Cfg := filepath.Join(dir, "just.v7.yaml")
	writeFile(t, v7Cfg, "version: \"7\"\ncommands: {}\n", 0o600)
	tomlCfg := filepath.Join(dir, "just.toml")
	writeFile(t, tomlCfg, "version = \"6\"\n", 0o600)
	validCfg := filepath.Join(dir, "just.yaml")
	writeFile(t, validCfg, "version: \"6\"\ncommands:\n  badvar:\n    steps:\n      - run: echo {{.missingVar}}\n", 0o600)

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"missing config", []string{"--output", "json"}, "no config file was found"},
		{"unsupported version", []string{"--config-file", v7Cfg, "--output", "json"}, "unsupported version"},
		{"unknown extension", []string{"--config-file", tomlCfg, "--output", "json"}, "unknown file type"},
		{"unknown alias", []string{"--config-file", validCfg, "missing"}, "no alias matched"},
		{"unsupported output", []string{"--config-file", validCfg, "--output", "xml"}, "output must be one of"},
		{"missing template var", []string{"--config-file", validCfg, "badvar"}, "unknown variable"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runDir := dir
			if tc.name == "missing config" {
				runDir = t.TempDir()
			}
			_, stderr, code := runJust(t, runDir, nil, nil, tc.args...)
			if code == 0 {
				t.Fatalf("%s: expected non-zero exit, got 0 (stderr=%q)", tc.name, stderr)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("%s: stderr missing %q:\n%s", tc.name, tc.want, stderr)
			}
		})
	}
}
