package parser

import (
	"strings"
	"testing"

	"github.com/jahid90/just/core/misc/lexer"
)

func TestParserEmptyAndLogicalOperators(t *testing.T) {
	emptyNode := NewParser(lexer.NewLexer(strings.NewReader("")).Run()).Parse()
	if emptyNode == nil || emptyNode.command != nil || emptyNode.andCommand != nil || emptyNode.orCommand != nil {
		t.Fatalf("expected empty CommandNode, got %+v", emptyNode)
	}

	andNode := NewParser(lexer.NewLexer(strings.NewReader("echo hi && ls -la")).Run()).Parse()
	if andNode.andCommand == nil {
		t.Fatalf("expected andCommand to be parsed, got %+v", andNode)
	}

	orNode := NewParser(lexer.NewLexer(strings.NewReader("false || echo fallback")).Run()).Parse()
	if orNode.orCommand == nil {
		t.Fatalf("expected orCommand to be parsed, got %+v", orNode)
	}

	exprNode := NewParser(lexer.NewLexer(strings.NewReader("COMMIT=$(git rev-list -1 HEAD) echo ok")).Run()).Parse()
	if exprNode.command == nil {
		t.Fatalf("expected command expression to be parsed, got %+v", exprNode)
	}
}
