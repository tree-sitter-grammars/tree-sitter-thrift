package tree_sitter_thrift_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_thrift "github.com/tree-sitter-grammars/tree-sitter-thrift/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_thrift.Language())
	if language == nil {
		t.Errorf("Error loading Thrift grammar")
	}
}
