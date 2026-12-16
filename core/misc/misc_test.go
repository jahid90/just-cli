package misc

import "testing"

func TestEllipsify(t *testing.T) {
	if got := Ellipsify("short", 10); got != "short" {
		t.Fatalf("expected %q, got %q", "short", got)
	}
	if got := Ellipsify("exact", 5); got != "exact" {
		t.Fatalf("expected %q, got %q", "exact", got)
	}
	if got := Ellipsify("this is a long description", 10); got != "this i ..." {
		t.Fatalf("expected %q, got %q", "this i ...", got)
	}
}

func TestRuneStack(t *testing.T) {
	s := NewRuneStack()
	if !s.IsEmpty() || s.Size() != 0 {
		t.Fatalf("expected empty stack, got size=%d", s.Size())
	}
	if _, err := s.Top(); err == nil {
		t.Fatal("expected Top() error on empty stack")
	}
	if _, err := s.Pop(); err == nil {
		t.Fatal("expected Pop() error on empty stack")
	}

	for _, r := range []rune{'a', 'b', 'c'} {
		if err := s.Push(r); err != nil {
			t.Fatalf("unexpected Push error: %v", err)
		}
	}
	if s.IsEmpty() || s.Size() != 3 || s.AsString() != "abc" {
		t.Fatalf("unexpected stack state: size=%d str=%q", s.Size(), s.AsString())
	}
	top, err := s.Top()
	if err != nil || top != 'c' {
		t.Fatalf("expected Top()='c', got %q (%v)", top, err)
	}
	popped, err := s.Pop()
	if err != nil || popped != 'c' || s.AsString() != "ab" {
		t.Fatalf("expected Pop()='c', got %q str=%q (%v)", popped, s.AsString(), err)
	}
	if err := s.Push('z'); err != nil || s.AsString() != "abz" {
		t.Fatalf("expected 'abz' after reuse push, got %q (%v)", s.AsString(), err)
	}
}
