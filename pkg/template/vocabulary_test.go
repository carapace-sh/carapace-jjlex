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
	keywords := vocab.SelfKeywordsOf("State")
	expected := map[string]string{"name": "String", "is_open": "Boolean"}
	if !reflect.DeepEqual(keywords, expected) {
		t.Errorf("expected %v, got %v", expected, keywords)
	}
	if kw := vocab.SelfKeywordsOf("Unknown"); kw != nil {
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
	if kw := vocab.SelfKeywordsOf("Ticket"); !reflect.DeepEqual(kw, map[string]string{"title": "InlineMarkdown"}) {
		t.Errorf("expected curated keywords, got %v", kw)
	}
	if kw := vocab.SelfKeywordsOf(""); kw != nil {
		t.Errorf("expected no keywords for empty self type in a dialect without Commit, got %v", kw)
	}
}

func TestCheckVocabularyBuiltIn(t *testing.T) {
	if errs := CheckVocabulary(jjVocabulary()); len(errs) > 0 {
		t.Errorf("built-in vocabulary is inconsistent: %v", errs)
	}
}

func TestCheckVocabulary(t *testing.T) {
	vocab := &Vocabulary{
		TypeMethods: map[string]map[string]Method{
			"Ticket": {
				"title":  {Return: "InlineMarkdown", NoArgs: true},
				"labels": {Return: "List<Label>", NoArgs: true},
			},
			"Label":          {"name": {Return: "String", NoArgs: true}},
			"InlineMarkdown": {"len": {Return: "Integer", NoArgs: true}},
			"Account":        {"handle": {Return: "String", NoArgs: true}},
		},
		SelfKeywords: map[string]map[string]string{
			"Ticket": {"title": "InlineMarkdown", "labels": "List<Label>", "ghost": "Mist"},
		},
		GlobalFuncTypes: map[string]string{
			"concat": "Template",
			"json":   "Nope",
		},
	}
	errs := CheckVocabulary(vocab)
	if len(errs) != 3 {
		t.Fatalf("expected 3 errors, got %d: %v", len(errs), errs)
	}
	want := []string{
		`global function json: unresolvable return type "Nope"`,
		`self keyword Ticket.ghost: unresolvable return type "Mist"`,
		`self keyword Ticket.ghost has no matching method`,
	}
	for i, w := range want {
		if errs[i].Error() != w {
			t.Errorf("error %d: expected %q, got %q", i, w, errs[i].Error())
		}
	}
	if errs := CheckVocabulary(nil); len(errs) == 0 {
		t.Error("expected error for nil vocabulary")
	}
}

func TestCheckVocabularyKeywordMismatch(t *testing.T) {
	vocab := &Vocabulary{
		TypeMethods: map[string]map[string]Method{
			"Ticket": {
				"title":  {Return: "String", NoArgs: true},
				"assign": {Return: "Account"},
			},
			"InlineMarkdown": {"len": {Return: "Integer", NoArgs: true}},
			"Account":        {"handle": {Return: "String", NoArgs: true}},
		},
		SelfKeywords: map[string]map[string]string{
			"Ticket": {"title": "InlineMarkdown", "assign": "Account"},
		},
	}
	errs := CheckVocabulary(vocab)
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(errs), errs)
	}
	want := []string{
		`self keyword Ticket.title returns "InlineMarkdown" but method returns "String"`,
		`self keyword Ticket.assign refers to a method that takes arguments`,
	}
	for i, w := range want {
		if errs[i].Error() != w {
			t.Errorf("error %d: expected %q, got %q", i, w, errs[i].Error())
		}
	}
}
