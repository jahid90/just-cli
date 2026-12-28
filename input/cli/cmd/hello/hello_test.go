package hello

import (
	"bytes"
	"context"
	"os"
	"testing"
)

func TestHelloWithUserSet(t *testing.T) {
	t.Setenv("USER", "alice")

	var buf bytes.Buffer
	cmd := Cmd()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"hello"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := buf.String(), "Hello, alice!\n"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestHelloWithoutUser(t *testing.T) {
	t.Setenv("USER", "")
	if err := os.Unsetenv("USER"); err != nil {
		t.Fatalf("failed to unset USER: %v", err)
	}

	var buf bytes.Buffer
	cmd := Cmd()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"hello"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := buf.String(), "Hello Stranger!\n"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
