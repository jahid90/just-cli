package lexer

import (
	"strings"
	"testing"
)

func TestLexerRunTokens(t *testing.T) {
	input := "FOO=bar, baz && echo $(whoami) || true"
	tb := NewLexer(strings.NewReader(input)).Run()

	expected := []struct {
		typ TokenType
		val string
	}{
		{IDENT, "FOO"},
		{ASSIGN, "="},
		{IDENT, "bar"},
		{COMMA, ","},
		{IDENT, "baz"},
		{AND, "&&"},
		{IDENT, "echo"},
		{EXPRS, "$("},
		{IDENT, "whoami"},
		{EXPRE, ")"},
		{OR, "||"},
		{IDENT, "true"},
	}

	for i, exp := range expected {
		if !tb.HasNext() {
			t.Fatalf("token %d: expected %v, buffer exhausted", i, exp)
		}
		tok := tb.Next()
		if tok.Type != exp.typ || tok.Value != exp.val {
			t.Fatalf("token %d: expected (%s, %q), got (%s, %q)", i, exp.typ, exp.val, tok.Type, tok.Value)
		}
	}

	if tb.HasNext() {
		t.Fatal("expected TokenBuffer to be exhausted after EOF")
	}
}
