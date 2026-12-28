package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempConfig(t *testing.T) string {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "just.yaml")
	content := strings.Join([]string{
		`version: "6"`,
		`commands:`,
		`  greet:`,
		`    description: Print greeting`,
		`    steps:`,
		`      - name: echo`,
		`        run: echo hi`,
	}, "\n") + "\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	return cfgPath
}

func TestRootHelpVersionAndHello(t *testing.T) {
	t.Run("help", func(t *testing.T) {
		var buf bytes.Buffer
		c := NewCommand("abc1234")
		c.Writer = &buf
		if err := c.Run(context.Background(), []string{"just"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		out := buf.String()
		for _, want := range []string{"just", "do", "hello", "--config-file"} {
			if !strings.Contains(out, want) {
				t.Fatalf("expected root help to contain %q, got:\n%s", want, out)
			}
		}
	})

	t.Run("version", func(t *testing.T) {
		var buf bytes.Buffer
		c := NewCommand("abc1234")
		c.Writer = &buf
		if err := c.Run(context.Background(), []string{"just", "--version"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := buf.String(); !strings.Contains(got, "1.0.0 - abc1234") {
			t.Fatalf("expected version to contain %q, got %q", "1.0.0 - abc1234", got)
		}
	})

	t.Run("hello", func(t *testing.T) {
		t.Setenv("USER", "tester")
		var buf bytes.Buffer
		c := NewCommand("abc1234")
		c.Writer = &buf
		if err := c.Run(context.Background(), []string{"just", "hello"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got, want := buf.String(), "Hello, tester!\n"; got != want {
			t.Fatalf("expected %q, got %q", want, got)
		}
	})
}

func TestRootAndDoFlagInheritance(t *testing.T) {
	cfg := writeTempConfig(t)

	commandCases := []struct {
		name string
		args []string
	}{
		{"inferred do on root", []string{"just", "--config-file", cfg, "--command", "greet"}},
		{"global config-file before do", []string{"just", "--config-file", cfg, "do", "--command", "greet"}},
		{"flags after do", []string{"just", "do", "--config-file", cfg, "--command", "greet"}},
	}

	for _, tc := range commandCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			c := NewCommand("abc1234")
			c.Writer = &buf
			if err := c.Run(context.Background(), tc.args); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := strings.TrimSpace(buf.String()); got != "echo hi" {
				t.Fatalf("expected %q, got %q", "echo hi", got)
			}
		})
	}

	t.Run("all flags before do", func(t *testing.T) {
		var buf bytes.Buffer
		c := NewCommand("abc1234")
		c.Writer = &buf
		if err := c.Run(context.Background(), []string{"just", "--config-file", cfg, "--output", "json", "do"}); err != nil {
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
	})

	execCases := []struct {
		name string
		args []string
	}{
		{"execute via inferred do", []string{"just", "--config-file", cfg, "greet"}},
		{"execute via explicit do", []string{"just", "--config-file", cfg, "do", "greet"}},
	}

	for _, tc := range execCases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCommand("abc1234")
			c.Writer = &bytes.Buffer{}
			if err := c.Run(context.Background(), tc.args); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
