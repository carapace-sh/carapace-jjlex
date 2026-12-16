package template

import (
	"reflect"
	"testing"
)

func TestParseForCompletionDialectNilVocabulary(t *testing.T) {
	if ctx := ParseForCompletionDialect("self.", nil); ctx.MethodType != "Commit" {
		t.Errorf("expected nil vocabulary to fall back to built-in, got MethodType %q", ctx.MethodType)
	}
}

func TestParseForCompletionEmptySelfType(t *testing.T) {
	if ctx := ParseForCompletion("self.", ""); ctx.MethodType != "Commit" {
		t.Errorf("expected empty selfType to default to Commit, got MethodType %q", ctx.MethodType)
	}
}

func TestParseForCompletionDialectSelfKeywords(t *testing.T) {
	vocab := &Vocabulary{
		TypeMethods: map[string]map[string]Method{
			"State": {
				"name":    {Return: "String", NoArgs: true},
				"is_open": {Return: "Boolean", NoArgs: true},
				"labels":  {Return: "List<Label>", NoArgs: true},
				"trim":    {Return: "String"},
			},
		},
	}
	keywords := vocab.selfKeywords("State")
	expected := map[string]string{"name": "String", "is_open": "Boolean"}
	if !reflect.DeepEqual(keywords, expected) {
		t.Errorf("expected %v, got %v", expected, keywords)
	}
	if kw := vocab.selfKeywords("Unknown"); kw != nil {
		t.Errorf("expected no keywords for unknown self type, got %v", kw)
	}
}

func TestVocabularyMethodReturnTypeDelegation(t *testing.T) {
	vocab := &Vocabulary{
		TypeMethods: map[string]map[string]Method{
			"Ticket": {"title": {Return: "String", NoArgs: true}},
		},
	}
	if rt := vocab.methodReturnType("Option<Ticket>", "title"); rt != "String" {
		t.Errorf("expected String via Option delegation, got %q", rt)
	}
	if rt := vocab.methodReturnType("List<Ticket>", "first"); rt != "Option<Ticket>" {
		t.Errorf("expected Option<Ticket> for first on typed list, got %q", rt)
	}
	if rt := vocab.methodReturnType("List<Ticket>", "skip"); rt != "List<Ticket>" {
		t.Errorf("expected List<Ticket> for skip, got %q", rt)
	}
	if rt := vocab.methodReturnType("List<Ticket>", "len"); rt != "" {
		t.Errorf("expected empty return for unknown list method without List entry, got %q", rt)
	}
}

func TestVocabularySelfKeywordDialect(t *testing.T) {
	vocab := &Vocabulary{
		SelfKeywords: map[string]map[string]string{
			"Ticket": {"title": "InlineMarkdown"},
		},
	}
	if kw := vocab.selfKeywords("Ticket"); !reflect.DeepEqual(kw, map[string]string{"title": "InlineMarkdown"}) {
		t.Errorf("expected curated keywords, got %v", kw)
	}
	if kw := vocab.selfKeywords(""); kw != nil {
		t.Errorf("expected no keywords for empty self type in a dialect without Commit, got %v", kw)
	}
}
