package jj

import (
	"reflect"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/fixture"
	"github.com/carapace-sh/carapace-jjlex/pkg/revset"
	"github.com/carapace-sh/carapace-jjlex/pkg/template"
	"github.com/carapace-sh/carapace/pkg/sandbox"
)

func TestActionSpecialSymbols(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionSpecialSymbols()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"@", "Current working copy commit",
		).Tag("special symbols"))
	})
}

func TestActionStringPatterns(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionStringPatterns()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"exact", "Exact match",
			"exact-i", "Exact match (case-insensitive)",
			"substring", "Substring match (default)",
			"substring-i", "Substring match (case-insensitive)",
			"glob", "Glob pattern match",
			"glob-i", "Glob pattern match (case-insensitive)",
			"regex", "Regular expression match",
			"regex-i", "Regular expression match (case-insensitive)",
		).Tag("string patterns"))
	})
}

func TestActionDatePatterns(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionDatePatterns()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"after", "Matches dates at or after the given date",
			"before", "Matches dates before (not including) the given date",
		).Tag("date patterns"))
	})
}

func TestActionRevsetPatterns(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionRevsetPatterns()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"exact", "Exact match",
			"exact-i", "Exact match (case-insensitive)",
			"substring", "Substring match (default)",
			"substring-i", "Substring match (case-insensitive)",
			"glob", "Glob pattern match",
			"glob-i", "Glob pattern match (case-insensitive)",
			"regex", "Regular expression match",
			"regex-i", "Regular expression match (case-insensitive)",
		).Tag("string patterns"))
	})
}

func TestActionFilesetPatterns(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionFilesetPatterns()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"cwd", "Cwd-relative path prefix (file or directory)",
			"file", "Cwd-relative exact file path (alias for cwd-file)",
			"cwd-file", "Cwd-relative exact file path",
			"glob", "Cwd-relative glob pattern (alias for cwd-glob)",
			"cwd-glob", "Cwd-relative glob pattern",
			"prefix-glob", "Cwd-relative prefix-glob pattern (alias for cwd-prefix-glob)",
			"cwd-prefix-glob", "Cwd-relative prefix-glob pattern",
			"root", "Workspace-relative path prefix (file or directory)",
			"root-file", "Workspace-relative exact file path",
			"root-glob", "Workspace-relative glob pattern",
			"root-prefix-glob", "Workspace-relative prefix-glob pattern",
			"glob-i", "Cwd-relative glob pattern, case-insensitive (alias for cwd-glob-i)",
			"cwd-glob-i", "Cwd-relative glob pattern (case-insensitive)",
			"prefix-glob-i", "Cwd-relative prefix-glob pattern, case-insensitive (alias for cwd-prefix-glob-i)",
			"cwd-prefix-glob-i", "Cwd-relative prefix-glob pattern (case-insensitive)",
			"root-glob-i", "Workspace-relative glob pattern (case-insensitive)",
			"root-prefix-glob-i", "Workspace-relative prefix-glob pattern (case-insensitive)",
		).Tag("fileset patterns"))
	})
}

func TestActionConfigTOMLArray(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return actionConfigTOMLArray(carapace.ActionValues("add", "diff", "log"))
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValues(`["`).NoSpace())
		s.Run(`["`).Expect(carapace.ActionValues("add", "diff", "log").Suffix(`"`).Prefix(`["`).NoSpace())
		s.Run(`["l`).Expect(carapace.ActionValues("log").Suffix(`"`).Prefix(`["`).NoSpace())
		s.Run(`["log", "d`).Expect(carapace.ActionValues("diff").Suffix(`"`).Prefix(`["log", "`).NoSpace())
		s.Run(`["log",`).Expect(carapace.ActionValues("add", "diff", "log").Suffix(`"`).Prefix(`["log", "`).NoSpace())
		s.Run(`["a,b", "l`).Expect(carapace.ActionValues("log").Suffix(`"`).Prefix(`["a,b", "`).NoSpace())
		s.Run(`["log", "diff", `).Expect(carapace.ActionValues("add", "diff", "log").Suffix(`"`).Prefix(`["log", "diff", "`).NoSpace())
	})
}

func TestActionConfigTOMLArrayContextArgs(t *testing.T) {
	// Verify that c.Args is correctly updated to the completed array elements
	// so bridge actions (which use c.Args) receive the right context.
	sandbox.Action(t, func() carapace.Action {
		return actionConfigTOMLArray(carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			return carapace.ActionValues(c.Args...)
		}))
	})(func(s *sandbox.Sandbox) {
		s.Run(`["`).Expect(carapace.ActionValues().Suffix(`"`).Prefix(`["`).NoSpace())                     // no completed elements
		s.Run(`["log", "d`).Expect(carapace.ActionValues("log").Suffix(`"`).Prefix(`["log", "`).NoSpace()) // one completed element
		s.Run(`["log", "diff", `).Expect(carapace.ActionValues("log", "diff").Suffix(`"`).Prefix(`["log", "diff", "`).NoSpace())
	})
}

func TestActionRevsetKeywordArgs(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionRevsetKeywordArgs("remote_bookmarks")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"remote", "Filter by remote name",
		).Tag("keyword arguments"))
	})
}

func TestActionRevsetKeywordArgsDiffLines(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionRevsetKeywordArgs("diff_lines")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"files", "Narrow search to fileset expression",
		).Tag("keyword arguments"))
	})
}

func TestActionRevsetKeywordArgsNone(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionRevsetKeywordArgs("parents")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValues())
	})
}

func TestActionRevsetOperatorsAttached(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionRevsetOperators(true)
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.Batch(
			carapace.ActionValuesDescribed(
				"-", "x-: Parents of x (repeatable)",
				"+", "x+: Children of x (repeatable)",
				"::", "x::: Descendants of x; x::y: Ancestors of y reachable from x; :: All visible commits",
				"..", "x..: Non-ancestors of x; x..y: Ancestors of y not ancestors of x; .. All visible commits excluding root",
			),
			carapace.ActionValuesDescribed(
				"&", "x & y: Intersection (both x and y)",
				"|", "x | y: Union (either x or y)",
				"~", "x ~ y: Difference (in x but not in y)",
			),
		).ToA().Tag("revset operators"))
	})
}

func TestActionRevsetOperatorsDetached(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionRevsetOperators(false)
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.Batch(
			carapace.ActionValuesDescribed(
				"::", "::x: Ancestors of x; :: All visible commits",
				"..", "..x: Ancestors of x excluding root; .. All visible commits excluding root",
				"~", "~x: Revisions not in x",
			),
			carapace.ActionValuesDescribed(
				"&", "x & y: Intersection (both x and y)",
				"|", "x | y: Union (either x or y)",
				"~", "x ~ y: Difference (in x but not in y)",
			),
		).ToA().Tag("revset operators"))
	})
}

func TestRevsetKeywordArgsLogic(t *testing.T) {
	args := revsetKeywordArgs("remote_bookmarks")
	if len(args) != 1 || args[0].name != "remote" {
		t.Errorf("expected remote keyword for remote_bookmarks, got %v", args)
	}

	args = revsetKeywordArgs("parents")
	if len(args) != 0 {
		t.Errorf("expected no keywords for parents, got %v", args)
	}

	args = revsetKeywordArgs("tracked_remote_tags")
	if len(args) != 1 || args[0].name != "remote" {
		t.Errorf("expected remote keyword for tracked_remote_tags, got %v", args)
	}

	args = revsetKeywordArgs("untracked_remote_bookmarks")
	if len(args) != 1 || args[0].name != "remote" {
		t.Errorf("expected remote keyword for untracked_remote_bookmarks, got %v", args)
	}

	args = revsetKeywordArgs("diff_lines")
	if len(args) != 1 || args[0].name != "files" {
		t.Errorf("expected files keyword for diff_lines, got %v", args)
	}

	args = revsetKeywordArgs("diff_lines_added")
	if len(args) != 1 || args[0].name != "files" {
		t.Errorf("expected files keyword for diff_lines_added, got %v", args)
	}

	args = revsetKeywordArgs("diff_lines_removed")
	if len(args) != 1 || args[0].name != "files" {
		t.Errorf("expected files keyword for diff_lines_removed, got %v", args)
	}
}

func TestParseTagValues(t *testing.T) {
	cases := []struct {
		name   string
		output string
		raw    bool
		want   []string
	}{
		{"single tag", "v1.0\tfirst commit\n", false, []string{"v1.0", "first commit"}},
		{"multiple tags on one commit", "v1.0 v2.0\tsome commit\n", false, []string{"v1.0", "some commit", "v2.0", "some commit"}},
		{"multiple commits", "v1.0\tfirst\nv2.0\tsecond\n", false, []string{"v1.0", "first", "v2.0", "second"}},
		{"raw strips display quotes", "\"parents(\"\tdesc\n", true, []string{"parents(", "desc"}},
		{"empty output", "", false, nil},
		{"no trailing newline", "v1.0\tfirst", false, []string{"v1.0", "first"}},
		{"trailing newline", "v1.0\tfirst\n", false, []string{"v1.0", "first"}},
		{"blank line is skipped", "v1.0\tfirst\n\nv2.0\tsecond\n", false, []string{"v1.0", "first", "v2.0", "second"}},
		{"non-tab line is skipped", "unexpected output line\n", false, nil},
		{"non-tab line without newline", "unexpected output line", false, nil},
		{"mixed tab and non-tab lines", "unexpected\nv1.0\tfirst\n", false, []string{"v1.0", "first"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseTagValues([]byte(tc.output), tc.raw)
			if len(tc.want) == 0 {
				if len(got) != 0 {
					t.Errorf("expected no values for %q, got %v", tc.output, got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseTagValues(%q, %v) = %v, want %v", tc.output, tc.raw, got, tc.want)
			}
		})
	}
}

func TestParseTabSeparatedLines(t *testing.T) {
	output := "main\tsome commit message\n\"main@\"\tquoted name\nfeature\tanother commit\n"
	vals := parseTabSeparatedLines([]byte(output))
	want := []string{
		"main", "some commit message",
		"\"main@\"", "quoted name",
		"feature", "another commit",
	}
	if !reflect.DeepEqual(vals, want) {
		t.Errorf("parseTabSeparatedLines(%q) = %v, want %v", output, vals, want)
	}
}

func TestParseLines(t *testing.T) {
	output := "origin https://github.com/foo\nupstream https://github.com/bar\n"
	lines := parseLines([]byte(output))
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0] != "origin https://github.com/foo" {
		t.Errorf("expected 'origin https://github.com/foo', got %q", lines[0])
	}
	if lines[1] != "upstream https://github.com/bar" {
		t.Errorf("expected 'upstream https://github.com/bar', got %q", lines[1])
	}
}

func TestParseLinesWithDescriptions(t *testing.T) {
	output := "abc123 fix bug\ndef456 add feature\n"
	result := parseDescribedLines([]byte(output))
	if len(result) != 4 {
		t.Fatalf("expected 4 values (2 pairs), got %d", len(result))
	}
	if result[0] != "abc123" || result[1] != "fix bug" {
		t.Errorf("expected 'abc123'/'fix bug', got %q/%q", result[0], result[1])
	}
	if result[2] != "def456" || result[3] != "add feature" {
		t.Errorf("expected 'def456'/'add feature', got %q/%q", result[2], result[3])
	}
}

func TestParseTomlAliases(t *testing.T) {
	output := []byte("revset-aliases.'HEAD' = '@-'\nrevset-aliases.trunk = 'main@origin'\nrevset-aliases.'grep:x' = 'description(regex:x)'\nother.key = 'value'\n")
	action := parseTomlAliases(output, "revset-aliases")
	sandbox.Action(t, func() carapace.Action {
		return action
	})(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"HEAD", "@-",
			"trunk", "main@origin",
			"grep", "description(regex:x)",
		))
	})
}

func TestParseTomlAliasesEmpty(t *testing.T) {
	output := []byte("")
	action := parseTomlAliases(output, "revset-aliases")
	ctx := carapace.NewContext()
	result := action.Invoke(ctx).ToA()
	_ = result
}

func TestParseLinesEmpty(t *testing.T) {
	lines := parseLines([]byte(""))
	if len(lines) != 0 {
		t.Errorf("expected 0 lines, got %d", len(lines))
	}
}

func TestParseLinesTrailingNewline(t *testing.T) {
	lines := parseLines([]byte("a\nb\n"))
	if len(lines) != 2 {
		t.Errorf("expected 2 lines, got %d: %v", len(lines), lines)
	}
}

func TestFlattenConfig(t *testing.T) {
	input := map[string]any{
		"ui": map[string]any{
			"color":  "auto",
			"editor": "hx",
		},
		"signing": map[string]any{
			"enabled": true,
		},
	}
	result := flattenConfig(input)
	if result["ui.color"] != "auto" {
		t.Errorf("expected 'auto', got %q", result["ui.color"])
	}
	if result["ui.editor"] != "hx" {
		t.Errorf("expected 'hx', got %q", result["ui.editor"])
	}
	if result["signing.enabled"] != "true" {
		t.Errorf("expected 'true', got %q", result["signing.enabled"])
	}
}

func TestFlattenConfigEmpty(t *testing.T) {
	result := flattenConfig(map[string]any{})
	if len(result) != 0 {
		t.Errorf("expected 0 entries, got %d", len(result))
	}
}

func TestHasPostfixOps(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"", false},
		{"@", false},
		{"bookmark", false},
		{"all()", false},
		{"bookmark-", true},
		{"bookmark+", true},
		{"bookmark--", true},
		{"bookmark++", true},
		{"parents(bookmark)-", true},
		{"parents(bookmark)+", true},
		{"parents(bookmark)", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			ctx := revset.ParseForCompletion(tt.input)
			if result := hasPostfixOps(ctx); result != tt.expected {
				t.Errorf("hasPostfixOps(%q) = %v, want %v (AttachedRevset=%q)", tt.input, result, tt.expected, ctx.AttachedRevset)
			}
		})
	}
}

func TestStripDisplayQuotes(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`"parents("`, `parents(`},
		{`"main"`, `main`},
		{`main`, `main`},
		{``, ``},
		{`"`, `"`},
		{`""`, ``},
		{`"unclosed`, `"unclosed`},
		{`a"b"c`, `a"b"c`},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := stripDisplayQuotes(tt.input)
			if result != tt.expected {
				t.Errorf("stripDisplayQuotes(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsStringPatternFunction(t *testing.T) {
	stringPatternFuncs := []string{
		"author", "author_name", "author_email",
		"committer", "committer_name", "committer_email",
		"description", "subject",
		"diff_lines", "diff_lines_added", "diff_lines_removed",
	}
	for _, name := range stringPatternFuncs {
		t.Run(name, func(t *testing.T) {
			if !isStringPatternFunction(name) {
				t.Errorf("isStringPatternFunction(%q) = false, want true", name)
			}
		})
	}

	nonStringPatternFuncs := []string{
		"parents", "children", "ancestors", "descendants",
		"heads", "roots", "all", "none", "root",
		"bookmarks", "tags", "files",
		"change_id", "commit_id",
		"author_date", "committer_date",
		"at_operation", "coalesce", "present", "connected",
	}
	for _, name := range nonStringPatternFuncs {
		t.Run(name, func(t *testing.T) {
			if isStringPatternFunction(name) {
				t.Errorf("isStringPatternFunction(%q) = true, want false", name)
			}
		})
	}
}

func TestActionTemplateFunctions(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionTemplateFunctions()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.Batch(
			carapace.ActionValuesDescribed(
				"true", "Boolean true literal",
				"false", "Boolean false literal",
			).Uid("jj", "template-function", "args", "false"),
			carapace.ActionValuesDescribed(
				"fill", "Fill lines at width",
				"indent", "Indent non-empty lines with prefix",
				"pad_start", "Left-justify with fill chars",
				"pad_end", "Right-justify with fill chars",
				"pad_centered", "Center with fill chars",
				"truncate_start", "Truncate from start",
				"truncate_end", "Truncate from end",
				"hash", "Hash and return hex digest",
				"label", "Apply color label",
				"hyperlink", "Render OSC 8 hyperlink",
				"raw_escape_sequence", "Preserve escape sequences",
				"stringify", "Format content to string",
				"json", "Serialize to JSON",
				"if", "Conditional evaluation",
				"coalesce", "First non-empty content",
				"concat", "Concatenate all",
				"join", "Insert separator between items",
				"separate", "Insert separator between non-empty items",
				"surround", "Wrap non-empty content",
				"config", "Look up config value",
				"revset", "Evaluate a revset expression",
				"git_web_url", "Convert git URL to HTTPS browse URL",
				"replace", "Replace matches using pattern",
				"try", "First successful result, suppresses runtime errors",
				"with", "Bind values to lambda name bindings",
			).Suffix("(").Uid("jj", "template-function", "args", "true"),
		).ToA().Tag("template functions"))
	})
}

func TestActionTemplateTypeMethodsTreeEntry(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionTemplateTypeMethods("TreeEntry")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"path", "RepoPath of the file",
			"normal_value", "Resolved value as Option<TreeValue>",
			"removed_values", "List of removed TreeValues (Option entries)",
			"added_values", "List of added TreeValues (Option entries)",
			"conflict", "Whether the file is conflicted",
			"conflict_side_count", "Number of conflict sides",
			"file_type", "File type as String",
			"executable", "Whether the file is executable",
		).Suffix("()").Uid("jj", "template-method-treeentry", "args", "false").
			Tag("template methods"))
	})
}

func TestActionTemplateTypeMethodsTreeValue(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionTemplateTypeMethods("TreeValue")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"object_id", "Full hex object ID as String",
			"file_type", "File type as String",
			"executable", "Whether the value is executable",
		).Suffix("()").Uid("jj", "template-method-treevalue", "args", "false").
			Tag("template methods"))
	})
}

func TestActionTemplateTypeMethodsWorkspaceRef(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionTemplateTypeMethods("WorkspaceRef")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"name", "Workspace name as RefSymbol",
			"current_workspace", "Whether this is the current workspace",
			"target", "Target Commit",
			"root", "Root path as Option<FsPath>",
		).Suffix("()").Uid("jj", "template-method-workspaceref", "args", "false").
			Tag("template methods"))
	})
}

// TestActionTemplateFunctionsIntegrity guards TemplateFunctions against
// zero-value map lookups: every key must match its entry and every entry
// must carry a name and description. Only true/false take no arguments.
func TestActionTemplateFunctionsIntegrity(t *testing.T) {
	for name, fn := range TemplateFunctions {
		if fn.Name != name {
			t.Errorf("key %q maps to entry with Name %q", name, fn.Name)
		}
		if fn.Description == "" {
			t.Errorf("function %q has no description", name)
		}
		wantArgs := name != "true" && name != "false"
		if fn.Args != wantArgs {
			t.Errorf("function %q: expected Args %v, got %v", name, wantArgs, fn.Args)
		}
	}
}

// TestActionTemplateFunctionsPartialInput verifies filtering and that the
// suffix "(" is applied for functions with arguments but not for literals.
func TestActionTemplateFunctionsPartialInput(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionTemplateFunctions()
	})(func(s *sandbox.Sandbox) {
		s.Run("tru").Expect(carapace.Batch(
			carapace.ActionValuesDescribed(
				"true", "Boolean true literal",
			).Uid("jj", "template-function", "args", "false"),
			carapace.ActionValuesDescribed(
				"truncate_end", "Truncate from end",
				"truncate_start", "Truncate from start",
			).Suffix("(").Uid("jj", "template-function", "args", "true"),
		).ToA().Tag("template functions"))
		s.Run("fil").Expect(carapace.ActionValuesDescribed(
			"fill", "Fill lines at width",
		).Suffix("(").Uid("jj", "template-function", "args", "true").Tag("template functions"))
	})
}

// TestActionTemplateContextNilHooks verifies that a nil hook completes
// nothing for its position while grammar-level positions still dispatch.
func TestActionTemplateContextNilHooks(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			ctx := &template.CompletionContext{PartialIdent: c.Value}
			switch c.Value {
			case "pattern":
				ctx.InPattern = true
				ctx.PatternName = "glob"
			case "method":
				ctx.MethodType = "Commit"
			case "function":
				ctx.Function = &template.FunctionContext{Name: "fill"}
			}
			return ActionTemplateContext(ctx, c.Value, carapace.ActionValues("expr"), TemplateContextHooks{})
		})
	})(func(s *sandbox.Sandbox) {
		s.Run("pattern").Expect(carapace.ActionValues())
		s.Run("method").Expect(carapace.ActionValues())
		s.Run("function").Expect(carapace.ActionValues())
	})
}

func TestActionTemplatesMapStart(t *testing.T) {
	prefix := `json({`
	sandbox.Action(t, func() carapace.Action {
		return ActionCommitTemplates()
	})(func(s *sandbox.Sandbox) {
		s.Run(`json({`).Expect(carapace.Batch(
			carapace.ActionValues("=>", ",", "}").Prefix(prefix),
			carapace.Batch(
				ActionTemplateFunctions(),
				ActionCommitKeywords(),
				carapace.ActionValuesDescribed("self", "Current context object (Commit)").Uid("jj", "template-keyword", "name", "self"),
				ActionStringPatterns().Suffix(":"),
			).ToA().NoSpace().Prefix(prefix),
			ActionTemplateOperators().NoSpace().Prefix(prefix),
		).ToA().NoSpace())
	})
}

// TestActionTemplatesAfterCompletedMethodCall verifies that a completed
// zero-arg method call dispatches to the operator/expression branch instead
// of the stale function-argument branch.
func TestActionTemplatesAfterCompletedMethodCall(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionCommitTemplates()
	})(func(s *sandbox.Sandbox) {
		s.Run(`description.upper()`).Expect(ActionTemplateOperators().NoSpace().Prefix(`description.upper()`))
		s.Run(`description.upper() +`).Expect(carapace.Batch(
			carapace.Batch(
				ActionTemplateFunctions(),
				ActionCommitKeywords(),
				carapace.ActionValuesDescribed("self", "Current context object (Commit)").Uid("jj", "template-keyword", "name", "self"),
				ActionStringPatterns().Suffix(":"),
			).ToA().NoSpace(),
			ActionTemplateOperators().NoSpace(),
		).ToA().NoSpace().Prefix(`description.upper() +`))
	})
}

func TestActionTemplateKeywordArgs(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionTemplateKeywordArgs("fill")
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.ActionValuesDescribed(
			"break_words", "Whether to break words longer than width",
		).Tag("keyword arguments"))
	})
}

func TestActionTemplatesKeywordArg(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionCommitTemplates()
	})(func(s *sandbox.Sandbox) {
		s.Run(`fill(bre`).Expect(ActionTemplateKeywordArgs("fill").Suffix("=").Prefix(`fill(`))
	})
}

func TestActionTemplatesWorkspaceRef(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionWorkspaceRefTemplates()
	})(func(s *sandbox.Sandbox) {
		s.Run("").Expect(carapace.Batch(
			ActionTemplateFunctions(),
			actionTemplateKeywords("WorkspaceRef"),
			carapace.ActionValuesDescribed("self", "Current context object (WorkspaceRef)").Uid("jj", "template-keyword", "name", "self"),
			ActionStringPatterns().Suffix(":"),
		).ToA().NoSpace())
	})
}

func TestActionTemplatesWorkspaceRefSelfMethod(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionWorkspaceRefTemplates()
	})(func(s *sandbox.Sandbox) {
		s.Run("self.").Expect(ActionTemplateTypeMethods("WorkspaceRef").Prefix("self."))
	})
}

func TestActionTemplatesRevsetStringArg(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionCommitTemplates()
	})(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CreateBookmark("main")

		// Inside revset("m, the string is a revset symbol reference:
		// offer bookmarks/tags/commits with the closing quote as suffix.
		s.Run(`revset("m`).Expect(actionTemplateRevsetStringNested(RevOpts{}.Default()).Escape().Suffix(`"`).Prefix(`revset("`).NoSpace())
	})
}

func TestActionTemplatesContainedInStringArg(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionCommitTemplates()
	})(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CreateBookmark("main")

		s.Run(`self.contained_in("m`).Expect(
			actionTemplateRevsetStringNested(RevOpts{}.Default()).Escape().Suffix(`"`).Prefix(`self.contained_in("`),
		)
	})
}

func TestActionTemplatesRevsetOperatorUnquoted(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return ActionCommitTemplates()
	})(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CreateBookmark("main")

		// Operators must appear unquoted in the completion output.
		r := s.Run(`revset("`)
		// The expected action mirrors what ActionTemplates produces.
		r.Expect(actionTemplateRevsetStringNested(RevOpts{}.Default()).Escape().Suffix(`"`).Prefix(`revset("`).NoSpace())
	})
}
