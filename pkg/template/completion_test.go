package template

import (
	"reflect"
	"slices"
	"testing"
)

func TestCompletionEmpty(t *testing.T) {
	ctx := ParseForCompletion("")
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasOperator(t, ctx, "!")
	assertHasOperator(t, ctx, "-")
}

func TestCompletionAfterCompleteExpression(t *testing.T) {
	ctx := ParseForCompletion("foo")
	assertHasExpected(t, ctx, ExpectedOperator)
	if ctx.PartialIdent != "foo" {
		t.Errorf("expected PartialIdent 'foo', got %q", ctx.PartialIdent)
	}
	assertHasOperator(t, ctx, "||")
	assertHasOperator(t, ctx, "&&")
	assertHasOperator(t, ctx, "==")
	assertHasOperator(t, ctx, "++")
}

func TestCompletionPartialIdentifier(t *testing.T) {
	ctx := ParseForCompletion("commi")
	if ctx.PartialIdent != "commi" {
		t.Errorf("expected PartialIdent 'commi', got %q", ctx.PartialIdent)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionAfterOperator(t *testing.T) {
	ctx := ParseForCompletion("foo && ")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionPrefixNegateAfterOperator(t *testing.T) {
	// After an infix operator, prefix - should be treated as negate, not infix minus.
	// The completion parser should offer ExpectedExpression (for the RHS of -).
	ctx := ParseForCompletion("foo + -")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionPrefixNegateAfterConcat(t *testing.T) {
	// After ++, prefix - should be treated as negate.
	ctx := ParseForCompletion("foo ++ -")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionPrefixNegateInRHS(t *testing.T) {
	// Prefix - after operator should parse as negate, so -bar should work.
	// Here the cursor is after -ba, so we should have operators available
	// (the expression -ba is complete).
	ctx := ParseForCompletion("foo + -ba")
	assertHasExpected(t, ctx, ExpectedOperator)
	if ctx.PartialIdent != "ba" {
		t.Errorf("expected PartialIdent 'ba', got %q", ctx.PartialIdent)
	}
}

func TestCompletionAfterLogicalOr(t *testing.T) {
	ctx := ParseForCompletion("foo || ")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionAfterConcat(t *testing.T) {
	ctx := ParseForCompletion("foo ++ ")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionInFunctionEmpty(t *testing.T) {
	ctx := ParseForCompletion("if(")
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "if" {
		t.Errorf("expected function name 'if', got %q", ctx.Function.Name)
	}
	if ctx.Function.ArgIndex != 0 {
		t.Errorf("expected arg index 0, got %d", ctx.Function.ArgIndex)
	}
}

func TestCompletionInFunctionAfterArg(t *testing.T) {
	ctx := ParseForCompletion("if(foo")
	assertHasExpected(t, ctx, ExpectedClosingParen)
	assertHasExpected(t, ctx, ExpectedComma)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	// 'foo' is partial (cursor at end), so argIndex is still 0
	if ctx.Function.ArgIndex != 0 {
		t.Errorf("expected arg index 0, got %d", ctx.Function.ArgIndex)
	}
}

func TestCompletionInFunctionMultipleArgs(t *testing.T) {
	ctx := ParseForCompletion("if(a, b")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	// 'a' is complete (followed by comma), 'b' is partial (cursor at end)
	if len(ctx.Function.Args) != 1 {
		t.Fatalf("expected 1 complete arg, got %d", len(ctx.Function.Args))
	}
	if ctx.PartialIdent != "b" {
		t.Errorf("expected partialIdent 'b', got %q", ctx.PartialIdent)
	}
}

func TestCompletionInFunctionAfterComma(t *testing.T) {
	ctx := ParseForCompletion("if(a, ")
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.ArgIndex != 1 {
		t.Errorf("expected arg index 1, got %d", ctx.Function.ArgIndex)
	}
}

func TestCompletionInFunctionKeywordArg(t *testing.T) {
	ctx := ParseForCompletion("label(foo")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.PartialIdent != "foo" {
		t.Errorf("expected PartialIdent 'foo', got %q", ctx.PartialIdent)
	}
}

func TestCompletionInFunctionAfterKeywordEquals(t *testing.T) {
	ctx := ParseForCompletion("label(color=")
	assertHasExpected(t, ctx, ExpectedExpression)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.KeywordArgName != "color" {
		t.Errorf("expected keyword arg name 'color', got %q", ctx.Function.KeywordArgName)
	}
}

func TestCompletionInParenthesized(t *testing.T) {
	ctx := ParseForCompletion("(foo")
	assertHasExpected(t, ctx, ExpectedClosingParen)
}

func TestCompletionInParenthesizedEmpty(t *testing.T) {
	ctx := ParseForCompletion("( ")
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
}

func TestCompletionPartialString(t *testing.T) {
	ctx := ParseForCompletion(`"fo`)
	if ctx.PartialString != "fo" {
		t.Errorf("expected PartialString 'fo', got %q", ctx.PartialString)
	}
	if ctx.StringQuote != '"' {
		t.Errorf("expected StringQuote \", got %c", ctx.StringQuote)
	}
	assertHasExpected(t, ctx, ExpectedStringClose)
}

func TestCompletionPartialRawString(t *testing.T) {
	ctx := ParseForCompletion(`'fo`)
	if ctx.PartialString != "fo" {
		t.Errorf("expected PartialString 'fo', got %q", ctx.PartialString)
	}
	if ctx.StringQuote != '\'' {
		t.Errorf("expected StringQuote ', got %c", ctx.StringQuote)
	}
	assertHasExpected(t, ctx, ExpectedStringClose)
}

func TestCompletionInPattern(t *testing.T) {
	ctx := ParseForCompletion("exact:")
	if !ctx.InPattern {
		t.Error("expected InPattern")
	}
	if ctx.PatternName != "exact" {
		t.Errorf("expected PatternName 'exact', got %q", ctx.PatternName)
	}
	assertHasExpected(t, ctx, ExpectedPatternValue)
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionInPatternWithPartialIdent(t *testing.T) {
	ctx := ParseForCompletion("exact:fo")
	if !ctx.InPattern {
		t.Error("expected InPattern")
	}
	if ctx.PatternName != "exact" {
		t.Errorf("expected PatternName 'exact', got %q", ctx.PatternName)
	}
}

func TestCompletionAfterNot(t *testing.T) {
	ctx := ParseForCompletion("!")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionAfterNegate(t *testing.T) {
	ctx := ParseForCompletion("-")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionAfterNegateExpression(t *testing.T) {
	ctx := ParseForCompletion("-foo")
	assertHasExpected(t, ctx, ExpectedOperator)
}

func TestCompletionMethodCall(t *testing.T) {
	ctx := ParseForCompletion("foo.")
	if ctx.PartialIdent != "" {
		t.Errorf("expected empty PartialIdent, got %q", ctx.PartialIdent)
	}
}

func TestCompletionNestedFunction(t *testing.T) {
	ctx := ParseForCompletion("if(label(")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "label" {
		t.Errorf("expected function name 'label', got %q", ctx.Function.Name)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
}

func TestCompletionEmptyFunctionCall(t *testing.T) {
	ctx := ParseForCompletion("if(true)")
	assertHasExpected(t, ctx, ExpectedOperator)
}

func TestCompletionBooleanLiteral(t *testing.T) {
	ctx := ParseForCompletion("true")
	assertHasExpected(t, ctx, ExpectedOperator)
}

func TestCompletionLambdaZeroArgs(t *testing.T) {
	ctx := ParseForCompletion("|| ")
	assertHasExpected(t, ctx, ExpectedExpression)
	if !ctx.InLambda {
		t.Error("expected InLambda")
	}
}

func TestCompletionLambdaWithArgs(t *testing.T) {
	ctx := ParseForCompletion("|x| ")
	assertHasExpected(t, ctx, ExpectedExpression)
	if !ctx.InLambda {
		t.Error("expected InLambda")
	}
	if len(ctx.LambdaParams) != 1 || ctx.LambdaParams[0] != "x" {
		t.Errorf("expected lambda params [x], got %v", ctx.LambdaParams)
	}
}

func TestCompletionInLambdaParams(t *testing.T) {
	ctx := ParseForCompletion("|x")
	assertHasExpected(t, ctx, ExpectedLambdaClose)
	if !ctx.InLambda {
		t.Error("expected InLambda")
	}
}

func TestCompletionConcatAfterExpression(t *testing.T) {
	ctx := ParseForCompletion("foo ++ bar")
	assertHasExpected(t, ctx, ExpectedOperator)
}

func TestCompletionInConcatMiddle(t *testing.T) {
	// "foo ++ " with cursor at end - expect expression
	ctx := ParseForCompletion("foo ++ ")
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionPrefixNot(t *testing.T) {
	ctx := ParseForCompletion("!foo")
	assertHasExpected(t, ctx, ExpectedOperator)
}

func TestCompletionInfixOperator(t *testing.T) {
	ctx := ParseForCompletion("foo && bar")
	assertHasExpected(t, ctx, ExpectedOperator)
}

func TestCompletionAfterKeywordArgValue(t *testing.T) {
	ctx := ParseForCompletion("label(color=red")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	assertHasExpected(t, ctx, ExpectedClosingParen)
	assertHasExpected(t, ctx, ExpectedComma)
}

func TestCompletionMethodCallOnExpression(t *testing.T) {
	ctx := ParseForCompletion("foo.bar(")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "bar" {
		t.Errorf("expected function name 'bar', got %q", ctx.Function.Name)
	}
	if !ctx.Function.IsMethod {
		t.Error("expected IsMethod")
	}
}

func TestCompletionMethodTypeSelf(t *testing.T) {
	ctx := ParseForCompletion("self.")
	if ctx.MethodType != "Commit" {
		t.Errorf("expected MethodType 'Commit', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeSelfPartial(t *testing.T) {
	ctx := ParseForCompletion("self.desc")
	if ctx.MethodType != "Commit" {
		t.Errorf("expected MethodType 'Commit', got %q", ctx.MethodType)
	}
	if ctx.PartialIdent != "desc" {
		t.Errorf("expected PartialIdent 'desc', got %q", ctx.PartialIdent)
	}
}

func TestCompletionMethodTypeChain(t *testing.T) {
	ctx := ParseForCompletion("self.description().")
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeDeepChain(t *testing.T) {
	ctx := ParseForCompletion("self.author().email().")
	if ctx.MethodType != "Email" {
		t.Errorf("expected MethodType 'Email', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeChangeId(t *testing.T) {
	ctx := ParseForCompletion("self.change_id().")
	if ctx.MethodType != "ChangeId" {
		t.Errorf("expected MethodType 'ChangeId', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeCommitKeyword(t *testing.T) {
	ctx := ParseForCompletion("description.sh")
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeGlobalFunction(t *testing.T) {
	ctx := ParseForCompletion("config().")
	if ctx.MethodType != "Option<ConfigValue>" {
		t.Errorf("expected MethodType 'Option<ConfigValue>', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeStringLiteral(t *testing.T) {
	ctx := ParseForCompletion(`"hello".`)
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeInteger(t *testing.T) {
	ctx := ParseForCompletion("42.")
	if ctx.MethodType != "Integer" {
		t.Errorf("expected MethodType 'Integer', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeBoolean(t *testing.T) {
	ctx := ParseForCompletion("true.")
	if ctx.MethodType != "Boolean" {
		t.Errorf("expected MethodType 'Boolean', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeShortestIdPrefix(t *testing.T) {
	ctx := ParseForCompletion("self.commit_id().shortest().")
	if ctx.MethodType != "ShortestIdPrefix" {
		t.Errorf("expected MethodType 'ShortestIdPrefix', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeSignature(t *testing.T) {
	ctx := ParseForCompletion("self.author().")
	if ctx.MethodType != "Signature" {
		t.Errorf("expected MethodType 'Signature', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeTimestamp(t *testing.T) {
	ctx := ParseForCompletion("self.author().timestamp().")
	if ctx.MethodType != "Timestamp" {
		t.Errorf("expected MethodType 'Timestamp', got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeOptionConfigValue(t *testing.T) {
	ctx := ParseForCompletion("config().as_string().")
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionPatternCaseInsensitive(t *testing.T) {
	ctx := ParseForCompletion("glob-i:")
	if !ctx.InPattern {
		t.Error("expected InPattern")
	}
	if ctx.PatternName != "glob-i" {
		t.Errorf("expected PatternName 'glob-i', got %q", ctx.PatternName)
	}
}

func TestCompletionTrailingComma(t *testing.T) {
	ctx := ParseForCompletion("if(a,")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
}

func TestCompletionPartialPipeOperator(t *testing.T) {
	// Single | at cursor is a partial || — should offer operators.
	ctx := ParseForCompletion("foo |")
	assertHasExpected(t, ctx, ExpectedOperator)
	assertHasOperator(t, ctx, "||")
	assertHasOperator(t, ctx, "&&")
}

func TestCompletionPartialAmpersandOperator(t *testing.T) {
	// Single & at cursor is a partial && — should offer operators.
	ctx := ParseForCompletion("foo &")
	assertHasExpected(t, ctx, ExpectedOperator)
	assertHasOperator(t, ctx, "&&")
}

func TestCompletionPartialEqualsOperator(t *testing.T) {
	// Single = at cursor is a partial == — should offer operators.
	ctx := ParseForCompletion("foo =")
	assertHasExpected(t, ctx, ExpectedOperator)
	assertHasOperator(t, ctx, "==")
}

func TestCompletionPartialBangOperator(t *testing.T) {
	// Single ! at cursor is a partial != — should offer operators.
	ctx := ParseForCompletion("foo !")
	assertHasExpected(t, ctx, ExpectedOperator)
	assertHasOperator(t, ctx, "!=")
}

func TestCompletionPartialPipeInFunction(t *testing.T) {
	// Single | inside function args should offer operators and closers.
	ctx := ParseForCompletion("if(a |")
	assertHasExpected(t, ctx, ExpectedOperator)
	assertHasExpected(t, ctx, ExpectedClosingParen)
	assertHasExpected(t, ctx, ExpectedComma)
	assertHasOperator(t, ctx, "||")
}

func TestCompletionMethodTypeStaleAfterConcat(t *testing.T) {
	// After ++, the type from the previous expression should NOT leak.
	// foo. should not report a method type from 42.
	ctx := ParseForCompletion("42 ++ foo.")
	if ctx.MethodType != "" {
		t.Errorf("expected empty MethodType after ++ with unknown identifier, got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeStaleAfterInfix(t *testing.T) {
	// After an infix operator, the type should not leak to the next expression.
	ctx := ParseForCompletion(`"hello" || foo.`)
	if ctx.MethodType != "" {
		t.Errorf("expected empty MethodType after || with unknown identifier, got %q", ctx.MethodType)
	}
}

func TestCompletionMethodTypeResetStillWorks(t *testing.T) {
	// Verify that normal method type tracking still works after the reset fix.
	ctx := ParseForCompletion("self.description().")
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionStringLiteralSuppressesOperators(t *testing.T) {
	ctx := ParseForCompletion(`if("foo`)
	if ctx.PartialString != "foo" {
		t.Errorf("expected PartialString 'foo', got %q", ctx.PartialString)
	}
	if ctx.StringQuote != '"' {
		t.Errorf("expected StringQuote '\"', got %q", ctx.StringQuote)
	}
	for _, op := range []string{"||", "&&", "==", "++"} {
		for _, v := range ctx.ValidOperators {
			if v.Op == op {
				t.Errorf("expected operator %q NOT offered inside unclosed string, but it was", op)
			}
		}
	}
}

func TestCompletionStringLiteralInFunctionSuppressesOperators(t *testing.T) {
	ctx := ParseForCompletion(`if("foo`)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "if" {
		t.Errorf("expected function 'if', got %q", ctx.Function.Name)
	}
	assertHasExpected(t, ctx, ExpectedClosingParen)
	assertHasExpected(t, ctx, ExpectedComma)
	for _, op := range []string{"||", "&&", "==", "++"} {
		for _, v := range ctx.ValidOperators {
			if v.Op == op {
				t.Errorf("expected operator %q NOT offered inside unclosed string in function, but it was", op)
			}
		}
	}
}

func TestCompletionOperatorInFunctionArg(t *testing.T) {
	ctx := ParseForCompletion(`if(a && `)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if len(ctx.Function.Args) != 0 {
		t.Fatalf("expected 0 complete args (incomplete after &&), got %d", len(ctx.Function.Args))
	}
	if ctx.Function.ArgIndex != 0 {
		t.Errorf("expected ArgIndex 0 (incomplete expression), got %d", ctx.Function.ArgIndex)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionOperatorInFunctionArgConcat(t *testing.T) {
	ctx := ParseForCompletion(`if(a ++ `)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if len(ctx.Function.Args) != 0 {
		t.Fatalf("expected 0 complete args (incomplete after ++), got %d", len(ctx.Function.Args))
	}
	if ctx.Function.ArgIndex != 0 {
		t.Errorf("expected ArgIndex 0 (incomplete expression), got %d", ctx.Function.ArgIndex)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestCompletionFunctionCallCompleteArgStillWorks(t *testing.T) {
	ctx := ParseForCompletion("if(a, b")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if len(ctx.Function.Args) != 1 {
		t.Fatalf("expected 1 complete arg, got %d", len(ctx.Function.Args))
	}
	if ctx.Function.ArgIndex != 1 {
		t.Errorf("expected ArgIndex 1, got %d", ctx.Function.ArgIndex)
	}
}

func TestCompletionNestedFunctionCallFuncStackCleanup(t *testing.T) {
	// After a complete function call closes, funcStack should be popped
	// correctly. The next function should not have stale funcStack entries.
	ctx := ParseForCompletion("if(true, x) ++ if(")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "if" {
		t.Errorf("expected function 'if', got %q", ctx.Function.Name)
	}
	if ctx.Function.ArgIndex != 0 {
		t.Errorf("expected ArgIndex 0 for second function, got %d", ctx.Function.ArgIndex)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
}

func TestCompletionConfigMethodChaining(t *testing.T) {
	// config() returns Option<ConfigValue>, so .as_string() should
	// resolve to String via Option<T> delegation. Without restoring
	// currentType after parseFunctionCallComp, the type was lost.
	ctx := ParseForCompletion(`config("key").as_string().`)
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionConfigMethodChainingDeep(t *testing.T) {
	// Chained: config().as_string().upper() → String → String
	ctx := ParseForCompletion(`config("key").as_string().upper().`)
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionConfigAsInteger(t *testing.T) {
	ctx := ParseForCompletion(`config("key").as_integer().`)
	if ctx.MethodType != "Integer" {
		t.Errorf("expected MethodType 'Integer', got %q", ctx.MethodType)
	}
}

func TestCompletionGlobalFunctionReturnType(t *testing.T) {
	// Verify that a global function's return type is tracked for method calls
	ctx := ParseForCompletion(`config("key").`)
	if ctx.MethodType != "Option<ConfigValue>" {
		t.Errorf("expected MethodType 'Option<ConfigValue>', got %q", ctx.MethodType)
	}
}

func TestCompletionLambdaParamTypeCommit(t *testing.T) {
	// parents returns List<Commit>, so |c| should resolve c to Commit
	ctx := ParseForCompletion("parents.map(|c| c.")
	if ctx.MethodType != "Commit" {
		t.Errorf("expected MethodType 'Commit', got %q", ctx.MethodType)
	}
}

func TestCompletionLambdaParamTypeCommitRef(t *testing.T) {
	// bookmarks returns List<CommitRef>, so |b| should resolve b to CommitRef
	ctx := ParseForCompletion("bookmarks.map(|b| b.")
	if ctx.MethodType != "CommitRef" {
		t.Errorf("expected MethodType 'CommitRef', got %q", ctx.MethodType)
	}
}

func TestCompletionLambdaParamTypeString(t *testing.T) {
	// description.lines() returns List<String>, so |s| should resolve s to String
	ctx := ParseForCompletion("description.lines().filter(|s| s.")
	if ctx.MethodType != "String" {
		t.Errorf("expected MethodType 'String', got %q", ctx.MethodType)
	}
}

func TestCompletionLambdaParamTypeTrailer(t *testing.T) {
	// trailers returns List<Trailer>, so |t| should resolve t to Trailer
	ctx := ParseForCompletion("trailers.map(|t| t.")
	if ctx.MethodType != "Trailer" {
		t.Errorf("expected MethodType 'Trailer', got %q", ctx.MethodType)
	}
}

func TestCompletionLambdaParamTypeChained(t *testing.T) {
	// After the lambda body, type tracking should resume normally
	ctx := ParseForCompletion(`parents.map(|c| c.commit_id().short()).`)
	if ctx.MethodType != "AnyList" {
		t.Errorf("expected MethodType 'AnyList' (map return), got %q", ctx.MethodType)
	}
}

func TestCompletionContainedIn(t *testing.T) {
	// self.contained_in() takes a Stringify revset argument (jj 0.47.0):
	// any template expression works, not just a string literal
	ctx := ParseForCompletion(`if(self.contained_in(`)
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "contained_in" {
		t.Errorf("expected function 'contained_in', got %q", ctx.Function.Name)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingParen)
}

func TestCompletionTrailersContainsKey(t *testing.T) {
	// trailers is List<Trailer>, contains_key is a specialized method
	ctx := ParseForCompletion("trailers.contains_key(")
	if ctx.Function == nil {
		t.Fatal("expected Function context")
	}
	if ctx.Function.Name != "contains_key" {
		t.Errorf("expected function 'contains_key', got %q", ctx.Function.Name)
	}
}

func TestCompletionRevsetFunctionChaining(t *testing.T) {
	// revset() returns List<Commit>: the .map(|c|...) lambda parameter
	// resolves to Commit, and method completion chains through it.
	ctx := ParseForCompletion(`revset("mine()").map(|c| c.`)
	if ctx.MethodType != "Commit" {
		t.Errorf("expected MethodType Commit, got %q", ctx.MethodType)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
}

// TestParseForCompletionDialectMatchesBuiltIn guards the built-in path
// against drift: ParseForCompletion must behave exactly like
// ParseForCompletionDialect with the built-in vocabulary.
func TestParseForCompletionDialectMatchesBuiltIn(t *testing.T) {
	inputs := []string{
		"", "self", "self.", "self.description",
		"description",
		"label(", "label(x, ",
		"json({\"a\": ",
		"revset(\"mai",
		"concat(x ++ ",
	}
	for _, input := range inputs {
		want := ParseForCompletion(input)
		got := ParseForCompletionDialect(input, jjVocabulary())
		if !reflect.DeepEqual(want, got) {
			t.Errorf("input %q: built-in and dialect dispatch differ\nwant %+v\ngot  %+v", input, want, got)
		}
	}
}

// TestParseForCompletionDialectEndToEnd verifies that a custom vocabulary
// drives method-call typing through the completion parser, including
// Option/List delegation, and that keywords are derived for dialect types.
func TestParseForCompletionDialectEndToEnd(t *testing.T) {
	vocab := &Vocabulary{
		TypeMethods: map[string]map[string]Method{
			"Ticket": {
				"title":   {Return: "String", NoArgs: true},
				"labels":  {Return: "List<Label>", NoArgs: true},
				"created": {Return: "Timestamp", NoArgs: true},
			},
			"Label": {
				"name": {Return: "String", NoArgs: true},
			},
			"Timestamp": {
				"ago":    {Return: "String", NoArgs: true},
				"format": {Return: "String"},
			},
		},
		SelfKeywords: map[string]map[string]string{
			"Ticket": {"title": "String", "labels": "List<Label>", "created": "Timestamp"},
		},
	}
	tests := []struct {
		input      string
		methodType string
	}{
		{"self.", "Ticket"},
		{"self.title.", "String"},
		{"self.labels.", "List<Label>"},
		{"self.labels.first.", "Option<Label>"},
		{"self.labels.first.name.", "String"},
		{"self.created.", "Timestamp"},
	}
	for _, tt := range tests {
		ctx := ParseForCompletionDialect(tt.input, vocab, "Ticket")
		if ctx.MethodType != tt.methodType {
			t.Errorf("input %q: expected MethodType %q, got %q", tt.input, tt.methodType, ctx.MethodType)
		}
	}
	if kw := vocab.SelfKeywordsOf("Label"); !reflect.DeepEqual(kw, map[string]string{"name": "String"}) {
		t.Errorf("expected derived Label keywords, got %v", kw)
	}
}

// TestCompletionSelfKeywordChaining verifies method completion after
// keyword and zero-arg method calls without parentheses.
func TestCompletionSelfKeywordChaining(t *testing.T) {
	tests := []struct {
		input      string
		methodType string
	}{
		{"self.", "Commit"},
		{"self.description.", "String"},
		{"self.description.upper.", "String"},
		{"self.bookmarks.first.", "Option<CommitRef>"},
		{"self.bookmarks.first.name.", "RefSymbol"},
		{"self.trailers.first.", "Option<Trailer>"},
	}
	for _, tt := range tests {
		ctx := ParseForCompletion(tt.input)
		if ctx.MethodType != tt.methodType {
			t.Errorf("input %q: expected MethodType %q, got %q", tt.input, tt.methodType, ctx.MethodType)
		}
	}
}

// TestCompletionAfterCompletedFunctionCall verifies that the function
// context is cleared once a call's closing paren is consumed: operators
// become valid again and the context reverts to the enclosing call.
func TestCompletionAfterCompletedFunctionCall(t *testing.T) {
	if ctx := ParseForCompletion("description.upper()"); ctx.Function != nil {
		t.Errorf("expected no function context after completed call, got %q", ctx.Function.Name)
	}
	assertHasExpected(t, ParseForCompletion("description.upper()"), ExpectedOperator)

	if ctx := ParseForCompletion("description.upper() ++"); ctx.Function != nil {
		t.Errorf("expected no function context after completed call, got %q", ctx.Function.Name)
	}
	ctx := ParseForCompletion("description.upper() ++")
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasOperator(t, ctx, "++")

	// Nested complete call: context reverts to the enclosing call.
	ctx = ParseForCompletion("label(description.upper(), ")
	if ctx.Function == nil || ctx.Function.Name != "label" || ctx.Function.ArgIndex != 1 {
		t.Errorf("expected enclosing label context with ArgIndex 1, got %+v", ctx.Function)
	}
	assertHasExpected(t, ctx, ExpectedExpression)
}

func TestMethodReturnTypeOptionDelegation(t *testing.T) {
	if rt := jjVocabulary().methodReturnType("Option<TreeValue>", "object_id"); rt != "String" {
		t.Errorf("expected String via Option delegation, got %q", rt)
	}
	if rt := jjVocabulary().methodReturnType("Option<Commit>", "description"); rt != "String" {
		t.Errorf("expected String via Option delegation, got %q", rt)
	}
	if rt := jjVocabulary().methodReturnType("List<Option<Commit>>", "first"); rt != "Option<Option<Commit>>" {
		t.Errorf("expected Option<Option<Commit>>, got %q", rt)
	}
	if rt := jjVocabulary().globalFunctionReturnType("revset"); rt != "List<Commit>" {
		t.Errorf("expected List<Commit> for revset, got %q", rt)
	}
	// with() (jj 0.48.0+) returns the lambda body's type, unknown statically.
	if rt := jjVocabulary().globalFunctionReturnType("with"); rt != "" {
		t.Errorf("expected empty return type for with, got %q", rt)
	}
	if _, ok := typeMethods["AnnotationLine"]["hunk_index"]; !ok {
		t.Error("expected AnnotationLine.hunk_index method to be defined (jj 0.48.0+)")
	}
}

// --- Helpers ---

func assertHasExpected(t *testing.T, ctx *CompletionContext, expected ExpectedToken) {
	t.Helper()
	if slices.Contains(ctx.ExpectedTokens, expected) {
		return
	}
	t.Errorf("expected %s in ExpectedTokens, got %v", expected, ctx.ExpectedTokens)
}

func TestCompletionMapStart(t *testing.T) {
	ctx := ParseForCompletion("json({")
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedMapArrow)
	assertHasExpected(t, ctx, ExpectedClosingBrace)
}

func TestCompletionMapAfterKey(t *testing.T) {
	ctx := ParseForCompletion(`json({"a" `)
	assertHasExpected(t, ctx, ExpectedMapArrow)
	assertHasExpected(t, ctx, ExpectedComma)
	assertHasExpected(t, ctx, ExpectedClosingBrace)
}

func TestCompletionMapAfterArrow(t *testing.T) {
	ctx := ParseForCompletion(`json({"a" => `)
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingBrace)
}

func TestCompletionMapAfterValue(t *testing.T) {
	ctx := ParseForCompletion(`json({"a" => "x"`)
	assertHasExpected(t, ctx, ExpectedComma)
	assertHasExpected(t, ctx, ExpectedClosingBrace)
}

func TestCompletionMapAfterComma(t *testing.T) {
	ctx := ParseForCompletion(`json({"a" => "x", `)
	assertHasExpected(t, ctx, ExpectedExpression)
	assertHasExpected(t, ctx, ExpectedClosingBrace)
}

func TestMethodReturnTypeListOption(t *testing.T) {
	if rt := jjVocabulary().methodReturnType("List<Commit>", "first"); rt != "Option<Commit>" {
		t.Errorf("expected Option<Commit>, got %q", rt)
	}
	if rt := jjVocabulary().methodReturnType("List<Commit>", "get"); rt != "Option<Commit>" {
		t.Errorf("expected Option<Commit> for get, got %q", rt)
	}
	if rt := jjVocabulary().methodReturnType("List<Commit>", "reverse"); rt != "List<Commit>" {
		t.Errorf("expected List<Commit> for reverse, got %q", rt)
	}
	if rt := jjVocabulary().methodReturnType("List<Trailer>", "contains_key"); rt != "Boolean" {
		t.Errorf("expected Boolean for contains_key, got %q", rt)
	}
	if rt := jjVocabulary().methodReturnType("AnyList", "join"); rt != "Template" {
		t.Errorf("expected Template for AnyList join, got %q", rt)
	}
}

func TestCompletionMapStringSuppressesMapTokens(t *testing.T) {
	// While inside an unclosed string (e.g. typing a JSON key), map tokens
	// must not be offered — matching the string-quote suppression rule used
	// elsewhere (operators are suppressed inside unclosed strings).
	ctx := ParseForCompletion(`json({"`)
	assertHasExpected(t, ctx, ExpectedStringClose)
	// map-specific tokens must not appear; `)` and `,` come from the
	// enclosing function-arg context (pre-existing behavior)
	for _, tok := range []ExpectedToken{ExpectedMapArrow, ExpectedClosingBrace} {
		if slices.Contains(ctx.ExpectedTokens, tok) {
			t.Errorf("unexpected %q while inside an unclosed string", tok.String())
		}
	}

	ctx = ParseForCompletion(`json({"a" => "x`)
	assertHasExpected(t, ctx, ExpectedStringClose)
	for _, tok := range []ExpectedToken{ExpectedMapArrow, ExpectedClosingBrace} {
		if slices.Contains(ctx.ExpectedTokens, tok) {
			t.Errorf("unexpected %q while inside an unclosed string", tok.String())
		}
	}
}

func TestCompletionMapValueMethod(t *testing.T) {
	ctx := ParseForCompletion(`json({"a" => self.`)
	if ctx.MethodType != "Commit" {
		t.Errorf("expected MethodType Commit, got %q", ctx.MethodType)
	}
	assertHasExpected(t, ctx, ExpectedClosingBrace)
}

func assertHasOperator(t *testing.T, ctx *CompletionContext, op string) {
	t.Helper()
	for _, v := range ctx.ValidOperators {
		if v.Op == op {
			return
		}
	}
	t.Errorf("expected operator %q in ValidOperators, got %v", op, ctx.ValidOperators)
}

func TestCompletionSelfTypeWorkspaceRef(t *testing.T) {
	ctx := ParseForCompletion("self.", "WorkspaceRef")
	if ctx.MethodType != "WorkspaceRef" {
		t.Fatalf("expected MethodType WorkspaceRef, got %q", ctx.MethodType)
	}
}

func TestCompletionWorkspaceRefKeywordType(t *testing.T) {
	ctx := ParseForCompletion("name.", "WorkspaceRef")
	if ctx.MethodType != "RefSymbol" {
		t.Fatalf("expected MethodType RefSymbol for WorkspaceRef keyword name, got %q", ctx.MethodType)
	}
}

func TestCompletionWorkspaceRefTargetKeyword(t *testing.T) {
	ctx := ParseForCompletion("target.", "WorkspaceRef")
	if ctx.MethodType != "Commit" {
		t.Fatalf("expected MethodType Commit for WorkspaceRef keyword target, got %q", ctx.MethodType)
	}
}

func TestCompletionSelfTypeDefaultCommit(t *testing.T) {
	ctx := ParseForCompletion("self.")
	if ctx.MethodType != "Commit" {
		t.Fatalf("expected MethodType Commit by default, got %q", ctx.MethodType)
	}
}
