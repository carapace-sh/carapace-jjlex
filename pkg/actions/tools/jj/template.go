package jj

import (
	"slices"
	"strconv"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/template"
)

// TemplateFunction describes a template global function of the template
// language.
type TemplateFunction struct {
	// Name is the function name.
	Name string
	// Description completes the function in the value description column.
	Description string
	// Args is true when the function takes arguments.
	Args bool
}

// TemplateFunctions contains jj's template global functions.
var TemplateFunctions = map[string]TemplateFunction{
	"true":                {Name: "true", Description: "Boolean true literal"},
	"false":               {Name: "false", Description: "Boolean false literal"},
	"fill":                {Name: "fill", Description: "Fill lines at width", Args: true},
	"indent":              {Name: "indent", Description: "Indent non-empty lines with prefix", Args: true},
	"pad_start":           {Name: "pad_start", Description: "Left-justify with fill chars", Args: true},
	"pad_end":             {Name: "pad_end", Description: "Right-justify with fill chars", Args: true},
	"pad_centered":        {Name: "pad_centered", Description: "Center with fill chars", Args: true},
	"truncate_start":      {Name: "truncate_start", Description: "Truncate from start", Args: true},
	"truncate_end":        {Name: "truncate_end", Description: "Truncate from end", Args: true},
	"hash":                {Name: "hash", Description: "Hash and return hex digest", Args: true},
	"label":               {Name: "label", Description: "Apply color label", Args: true},
	"hyperlink":           {Name: "hyperlink", Description: "Render OSC 8 hyperlink", Args: true},
	"raw_escape_sequence": {Name: "raw_escape_sequence", Description: "Preserve escape sequences", Args: true},
	"stringify":           {Name: "stringify", Description: "Format content to string", Args: true},
	"json":                {Name: "json", Description: "Serialize to JSON", Args: true},
	"if":                  {Name: "if", Description: "Conditional evaluation", Args: true},
	"coalesce":            {Name: "coalesce", Description: "First non-empty content", Args: true},
	"concat":              {Name: "concat", Description: "Concatenate all", Args: true},
	"join":                {Name: "join", Description: "Insert separator between items", Args: true},
	"separate":            {Name: "separate", Description: "Insert separator between non-empty items", Args: true},
	"surround":            {Name: "surround", Description: "Wrap non-empty content", Args: true},
	"config":              {Name: "config", Description: "Look up config value", Args: true},
	"revset":              {Name: "revset", Description: "Evaluate a revset expression", Args: true},
	"git_web_url":         {Name: "git_web_url", Description: "Convert git URL to HTTPS browse URL", Args: true},
	"replace":             {Name: "replace", Description: "Replace matches using pattern", Args: true},
	"try":                 {Name: "try", Description: "First successful result, suppresses runtime errors", Args: true},
	"with":                {Name: "with", Description: "Bind values to lambda name bindings", Args: true},
}

// ActionTemplateFunction completes a single template function value,
// identified by the given documentation app (e.g. "jj").
func ActionTemplateFunction(app string, fn TemplateFunction) carapace.Action {
	action := carapace.ActionValuesDescribed(fn.Name, fn.Description).
		Uid(app, "template-function", "args", strconv.FormatBool(fn.Args))
	if fn.Args {
		action = action.Suffix("(")
	}
	return action
}

// ActionTemplateFunctions completes template global function names.
//
//	if (conditional)
//	label (apply color label)
func ActionTemplateFunctions() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		batch := carapace.Batch()
		for _, fn := range []TemplateFunction{
			TemplateFunctions["true"],
			TemplateFunctions["false"],
			TemplateFunctions["fill"],
			TemplateFunctions["indent"],
			TemplateFunctions["pad_start"],
			TemplateFunctions["pad_end"],
			TemplateFunctions["pad_centered"],
			TemplateFunctions["truncate_start"],
			TemplateFunctions["truncate_end"],
			TemplateFunctions["hash"],
			TemplateFunctions["label"],
			TemplateFunctions["hyperlink"],
			TemplateFunctions["raw_escape_sequence"],
			TemplateFunctions["stringify"],
			TemplateFunctions["json"],
			TemplateFunctions["if"],
			TemplateFunctions["coalesce"],
			TemplateFunctions["concat"],
			TemplateFunctions["join"],
			TemplateFunctions["separate"],
			TemplateFunctions["surround"],
			TemplateFunctions["config"],
			TemplateFunctions["revset"],
			TemplateFunctions["git_web_url"],
			TemplateFunctions["replace"],
			TemplateFunctions["try"],
			TemplateFunctions["with"],
		} {
			batch = append(batch, ActionTemplateFunction("jj", fn))
		}
		return batch.ToA()
	}).Tag("template functions")
}

// ActionCommitKeywords completes Commit keyword identifiers available in
// commit templates (equivalent to self.method() calls).
// Only includes keywords that return types directly usable as Template output
// (String, Boolean, Integer, Option<T>) — excludes List<T> types that would
// cause "Expected expression of type Template" errors.
//
//	change_id (ChangeId of the commit)
//	description (commit description as String)
func ActionCommitKeywords() carapace.Action {
	return actionTemplateKeywords("Commit")
}

// ActionTemplateKeywords completes keyword identifiers available for a template
// self type (equivalent to self.method() calls).
func actionTemplateKeywords(self string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if self == "" {
			self = "Commit"
		}
		keywords := template.SelfKeywords(string(self))
		if len(keywords) == 0 {
			return carapace.ActionValues()
		}

		type kv struct{ k, v string }
		pairs := make([]kv, 0, len(keywords))
		for name, ret := range keywords {
			pairs = append(pairs, kv{name, templateKeywordDescription(string(self), name, ret)})
		}
		slices.SortFunc(pairs, func(a, b kv) int { return strings.Compare(a.k, b.k) })
		vals := make([]string, 0, len(pairs)*2)
		for _, pair := range pairs {
			vals = append(vals, pair.k, pair.v)
		}

		tag := strings.ToLower(string(self)) + " keywords"
		action := carapace.ActionValuesDescribed(vals...)
		if self == "Commit" {
			// Preserve existing UID for Commit keywords for compatibility.
			action = action.Uid("jj", "template-method-commit", "args", "false")
		} else {
			action = action.Uid("jj", "template-keyword-"+strings.ToLower(string(self)))
		}
		return action.Tag(tag)
	})
}

func templateKeywordDescription(selfType, name, ret string) string {
	for _, m := range templateTypeMethods(selfType) {
		if m.name == name {
			return m.description
		}
	}
	return ret
}

// ActionTemplateOperators completes template operators.
//
//	++ (concatenation)
//	&& (logical and)
func ActionTemplateOperators() carapace.Action {
	return carapace.ActionValuesDescribed(
		"++", "Concatenation",
		"||", "Logical or",
		"&&", "Logical and",
		"==", "Equal",
		"!=", "Not equal",
		">=", "Greater than or equal",
		">", "Greater than",
		"<=", "Less than or equal",
		"<", "Less than",
		"+", "Addition",
		"-", "Subtraction",
		"*", "Multiplication",
		"/", "Division",
		"%", "Remainder",
		"!", "Logical not",
	).Uid("jj", "template-operator").Tag("template operators")
}

// ActionConfigListTemplates completes jj config list template expressions.
// config list uses custom keywords rather than self methods.
func ActionConfigListTemplates() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		ctx := template.ParseForCompletion(c.Value)
		return actionConfigListTemplate(ctx, c.Value)
	})
}

// TemplateContextHooks supplies dialect-specific completion for template
// positions that depend on the dialect's vocabulary. A nil hook completes
// nothing for its position.
type TemplateContextHooks struct {
	// PatternValue completes the value of a string pattern such as `glob:…`.
	PatternValue func(ctx *template.CompletionContext) carapace.Action
	// Methods completes method names for a template type.
	Methods func(typeName string) carapace.Action
	// FunctionArg completes the arguments of a function call.
	FunctionArg func(ctx *template.CompletionContext) carapace.Action
}

// ActionTemplateContext dispatches completion for a template position,
// mirroring the completion context produced by the parser. Grammar-level
// positions (operators, map literals, closing brackets) are handled here;
// vocabulary-dependent positions are delegated to the hooks.
func ActionTemplateContext(ctx *template.CompletionContext, value string, expression carapace.Action, hooks TemplateContextHooks) carapace.Action {
	none := func() carapace.Action { return carapace.ActionValues() }

	prefix := value[:len(value)-len(ctx.PartialIdent)]
	if ctx.StringQuote != 0 {
		prefix = value[:len(value)-len(ctx.PartialString)]
	}

	if ctx.InPattern {
		if hooks.PatternValue == nil {
			return none()
		}
		return hooks.PatternValue(ctx).Prefix(prefix)
	}
	if ctx.MethodType != "" {
		if hooks.Methods == nil {
			return none()
		}
		return hooks.Methods(ctx.MethodType).Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedMapArrow) || expectsTemplateToken(ctx, template.ExpectedClosingBrace) {
		var tokens []string
		if expectsTemplateToken(ctx, template.ExpectedMapArrow) {
			tokens = append(tokens, "=>")
		}
		if expectsTemplateToken(ctx, template.ExpectedComma) {
			tokens = append(tokens, ",")
		}
		if expectsTemplateToken(ctx, template.ExpectedClosingBrace) {
			tokens = append(tokens, "}")
		}
		batch := carapace.Batch(carapace.ActionValues(tokens...).Prefix(prefix))
		if expectsTemplateToken(ctx, template.ExpectedExpression) {
			batch = append(batch, expression.Prefix(prefix))
		}
		if expectsTemplateToken(ctx, template.ExpectedOperator) {
			batch = append(batch, ActionTemplateOperators().NoSpace().Prefix(prefix))
		}
		return batch.ToA()
	}
	if ctx.Function != nil {
		if hooks.FunctionArg == nil {
			return none()
		}
		return hooks.FunctionArg(ctx).Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedExpression) && expectsTemplateToken(ctx, template.ExpectedOperator) {
		return carapace.Batch(
			expression,
			ActionTemplateOperators(),
		).ToA().NoSpace().Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedExpression) {
		return expression.Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedOperator) {
		return ActionTemplateOperators().NoSpace().Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedClosingParen) {
		return carapace.ActionValues(")").Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedComma) {
		return carapace.ActionValues(",").Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedEquals) {
		return carapace.ActionValues("=").Prefix(prefix)
	}
	if expectsTemplateToken(ctx, template.ExpectedLambdaClose) {
		return carapace.ActionValues("|").Prefix(prefix)
	}
	return expression.Prefix(prefix)
}

// actionTemplateContext dispatches completion for a template position with
// jj's vocabulary hooks.
func actionTemplateContext(ctx *template.CompletionContext, value string, expression carapace.Action) carapace.Action {
	return ActionTemplateContext(ctx, value, expression, TemplateContextHooks{
		PatternValue: actionForTemplatePatternValue,
		Methods:      ActionTemplateTypeMethods,
		FunctionArg:  actionForTemplateFunctionArg,
	})
}

func actionConfigListTemplate(ctx *template.CompletionContext, value string) carapace.Action {
	return actionTemplateContext(ctx, value, actionConfigListTemplateExpression())
}

func actionConfigListTemplateExpression() carapace.Action {
	return carapace.Batch(
		ActionTemplateFunctions(),
		ActionConfigListTemplateKeywords(),
		ActionStringPatterns().Suffix(":"),
	).ToA().NoSpace()
}

// ActionConfigListTemplateKeywords completes keywords for jj config list templates.
func ActionConfigListTemplateKeywords() carapace.Action {
	return carapace.ActionValuesDescribed(
		"name", "Config name, in TOML dotted key format",
		"overridden", "True if the value is shadowed by other",
		"path", "Path to the config file",
		"source", "Source of the value",
		"value", "Value to be formatted in TOML syntax",
	).Tag("config list keywords").Uid("jj", "template-keyword-configlist")
}

// ActionCommitTemplates completes Commit template expressions.
func ActionCommitTemplates() carapace.Action { return actionTemplates("Commit") }

// ActionWorkspaceRefTemplates completes WorkspaceRef template expressions.
func ActionWorkspaceRefTemplates() carapace.Action { return actionTemplates("WorkspaceRef") }

// ActionOperationTemplates completes Operation template expressions.
func ActionOperationTemplates() carapace.Action { return actionTemplates("Operation") }

// ActionCommitRefTemplates completes CommitRef template expressions.
func ActionCommitRefTemplates() carapace.Action { return actionTemplates("CommitRef") }

// ActionTreeEntryTemplates completes TreeEntry template expressions.
func ActionTreeEntryTemplates() carapace.Action { return actionTemplates("TreeEntry") }

// ActionTreeDiffEntryTemplates completes TreeDiffEntry template expressions.
func ActionTreeDiffEntryTemplates() carapace.Action { return actionTemplates("TreeDiffEntry") }

// ActionCommitEvolutionEntryTemplates completes CommitEvolutionEntry template expressions.
func ActionCommitEvolutionEntryTemplates() carapace.Action {
	return actionTemplates("CommitEvolutionEntry")
}

// ActionAnnotationLineTemplates completes AnnotationLine template expressions.
func ActionAnnotationLineTemplates() carapace.Action { return actionTemplates("AnnotationLine") }

func actionTemplates(self string) carapace.Action {
	if self == "" {
		self = "Commit"
	}
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		ctx := template.ParseForCompletion(c.Value, string(self))
		return actionTemplateContext(ctx, c.Value, actionTemplateExpression(ctx, self))
	})
}

func expectsTemplateToken(ctx *template.CompletionContext, token template.ExpectedToken) bool {
	return slices.Contains(ctx.ExpectedTokens, token)
}

func actionTemplateExpression(_ *template.CompletionContext, self string) carapace.Action {
	return carapace.Batch(
		ActionTemplateFunctions(),
		actionTemplateKeywords(self),
		carapace.ActionValuesDescribed("self", "Current context object ("+string(self)+")").
			Uid("jj", "template-keyword", "name", "self"),
		ActionStringPatterns().Suffix(":"),
	).ToA().NoSpace()
}

func actionForTemplateFunctionArg(ctx *template.CompletionContext) carapace.Action {
	fn := ctx.Function
	if fn.IsZeroArg {
		return carapace.ActionValues(")")
	}

	// Keyword argument name completion (e.g. fill(bre -> break_words=).
	// The template parser sets ExpectedEquals when a partial identifier
	// appears as the current function argument.
	if len(templateKeywordArgs(fn.Name)) > 0 && expectsTemplateToken(ctx, template.ExpectedEquals) {
		return ActionTemplateKeywordArgs(fn.Name).Suffix("=")
	}

	// Inside a quoted string argument: revset() and contained_in() take a
	// revset Stringify, so the string is a symbol reference (bookmark, tag,
	// commit). Match the revset completion behavior: offer only symbols
	// valid inside quotes, closing quote as suffix. The caller applies
	// c.Value-minus-PartialString as prefix.
	if ctx.StringQuote != 0 && isRevsetStringFunction(fn) {
		return actionTemplateRevsetStringNested(RevOpts{}.Default()).Escape().Suffix(string(ctx.StringQuote)).NoSpace()
	}

	switch fn.Name {
	case "config":
		return ActionConfigs(true).NoSpace()
	default:
		return carapace.Batch(
			ActionTemplateFunctions(),
			ActionStringPatterns().Suffix(":"),
		).ToA().NoSpace()
	}
}

// isRevsetStringFunction returns true for template functions whose quoted
// string argument is a revset symbol reference rather than generic content:
// the global revset() function and the contained_in() method on Commit.
func isRevsetStringFunction(fn *template.FunctionContext) bool {
	if !fn.IsMethod && fn.Name == "revset" {
		return true
	}
	return fn.IsMethod && fn.Name == "contained_in"
}

// templateKeywordArgs returns the keyword arguments available for a template
// global function. Only functions registered with expect_named_arguments in
// jj v0.48.0 (cli/src/template_builder.rs, cli/src/commit_templater.rs) accept
// keyword arguments; the other optional parameters are positional only (e.g.
// hyperlink fallback, if else, config name, revset query).
func templateKeywordArgs(funcName string) []keywordArg {
	switch funcName {
	case "fill":
		return []keywordArg{{"break_words", "Whether to break words longer than width"}}
	case "pad_start", "pad_end", "pad_centered":
		return []keywordArg{{"fill_char", "Character used to pad the content"}}
	case "truncate_start", "truncate_end":
		return []keywordArg{{"ellipsis", "Ellipsis shown for truncated content"}}
	case "git_web_url":
		return []keywordArg{{"remote", "Remote name (defaults to origin)"}}
	}
	return nil
}

// ActionTemplateKeywordArgs completes keyword argument names for a template
// global function.
//
//	break_words (Whether to break words longer than width)
func ActionTemplateKeywordArgs(funcName string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		args := templateKeywordArgs(funcName)
		if len(args) == 0 {
			return carapace.ActionValues()
		}
		vals := make([]string, 0, len(args)*2)
		for _, kw := range args {
			vals = append(vals, kw.name, kw.description)
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("keyword arguments").
		Uid("jj", "template-keyword-arg", "fn", funcName)
}

// ActionTemplateTypeMethods completes method names for a template type.
//
//	description (Commit method: description as String)
//	short (String method: shortened form)
func ActionTemplateTypeMethods(typeName string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		methods := templateTypeMethods(typeName)
		if len(methods) == 0 {
			return carapace.ActionValues()
		}
		noArgs := make([]string, 0, len(methods)*2)
		withArgs := make([]string, 0, len(methods)*2)
		for _, m := range methods {
			if m.noArgs {
				noArgs = append(noArgs, m.name, m.description)
			} else {
				withArgs = append(withArgs, m.name, m.description)
			}
		}
		batch := carapace.Batch()
		if len(noArgs) > 0 {
			batch = append(batch, carapace.ActionValuesDescribed(noArgs...).
				Suffix("()").
				Uid("jj", "template-method-"+strings.ToLower(typeName), "args", "false"))
		}
		if len(withArgs) > 0 {
			batch = append(batch, carapace.ActionValuesDescribed(withArgs...).
				Suffix("(").
				Uid("jj", "template-method-"+strings.ToLower(typeName), "args", "true"))
		}
		return batch.ToA()
	}).Tag("template methods")
}

type templateMethod struct {
	name        string
	description string
	noArgs      bool
}

func templateTypeMethods(typeName string) []templateMethod {
	switch typeName {
	case "Commit":
		return []templateMethod{
			{"description", "Commit description as String", true},
			{"trailers", "List of Trailer objects", true},
			{"change_id", "ChangeId of the commit", true},
			{"commit_id", "CommitId of the commit", true},
			{"parents", "List of parent Commits", true},
			{"author", "Signature of the author", true},
			{"committer", "Signature of the committer", true},
			{"signature", "Cryptographic signature", true},
			{"mine", "Whether authored by current user", true},
			{"working_copies", "List of WorkspaceRef objects", true},
			{"current_working_copy", "Whether this is the current working copy", true},
			{"bookmarks", "List of all CommitRef bookmarks", true},
			{"local_bookmarks", "List of local CommitRef bookmarks", true},
			{"remote_bookmarks", "List of remote CommitRef bookmarks", true},
			{"tags", "List of all CommitRef tags", true},
			{"local_tags", "List of local CommitRef tags", true},
			{"remote_tags", "List of remote CommitRef tags", true},
			{"divergent", "Whether this commit is divergent", true},
			{"hidden", "Whether this commit is hidden", true},
			{"change_offset", "Change offset for divergent commits", true},
			{"immutable", "Whether this commit is immutable", true},
			{"contained_in", "Whether contained in revset", false},
			{"conflict", "Whether this commit has conflicts", true},
			{"empty", "Whether this commit modifies no files", true},
			{"diff", "TreeDiff of changes", false},
			{"files", "List of TreeEntry files", false},
			{"conflicted_files", "List of conflicted TreeEntry files", true},
			{"root", "Whether this is the root commit", true},
		}
	case "ChangeId":
		return []templateMethod{
			{"normal_hex", "Normal hex representation", true},
			{"short", "Shortened hex string", false},
			{"shortest", "Shortest unique prefix", false},
		}
	case "CommitId":
		return []templateMethod{
			{"short", "Shortened hex string", false},
			{"shortest", "Shortest unique prefix", false},
		}
	case "String":
		return []templateMethod{
			{"len", "Length of the string", true},
			{"contains", "Whether string contains needle", false},
			{"match", "Match against string pattern", false},
			{"starts_with", "Whether string starts with needle", false},
			{"ends_with", "Whether string ends with needle", false},
			{"remove_prefix", "Remove prefix if present", false},
			{"remove_suffix", "Remove suffix if present", false},
			{"trim", "Trim whitespace from both ends", true},
			{"trim_start", "Trim whitespace from start", true},
			{"trim_end", "Trim whitespace from end", true},
			{"substr", "Extract substring by index", false},
			{"first_line", "First line of the string", true},
			{"lines", "Split into List of lines", true},
			{"split", "Split by separator pattern", false},
			{"replace", "Replace matches with replacement", false},
			{"upper", "Convert to uppercase", true},
			{"lower", "Convert to lowercase", true},
			{"escape_json", "Escape for JSON string", true},
		}
	case "ByteString":
		return []templateMethod{
			{"len", "Length of the byte string", true},
			{"contains", "Whether byte string contains needle", false},
			{"match", "Match against string pattern", false},
			{"starts_with", "Whether byte string starts with needle", false},
			{"ends_with", "Whether byte string ends with needle", false},
			{"remove_prefix", "Remove prefix if present", false},
			{"remove_suffix", "Remove suffix if present", false},
			{"trim", "Trim whitespace from both ends", true},
			{"trim_start", "Trim whitespace from start", true},
			{"trim_end", "Trim whitespace from end", true},
			{"substr", "Extract substring by index", false},
			{"first_line", "First line of the byte string", true},
			{"lines", "Split into List of lines", true},
			{"split", "Split by separator pattern", false},
			{"replace", "Replace matches with replacement", false},
			{"upper", "Convert to uppercase", true},
			{"lower", "Convert to lowercase", true},
		}
	case "Signature":
		return []templateMethod{
			{"name", "Name of the person", true},
			{"email", "Email address as Email type", true},
			{"timestamp", "Timestamp of the signature", true},
		}
	case "Email":
		return []templateMethod{
			{"local", "Local part of the email", true},
			{"domain", "Domain part of the email", true},
		}
	case "Timestamp":
		return []templateMethod{
			{"ago", "Relative time string (e.g. '2 hours ago')", true},
			{"format", "Format with strftime pattern", false},
			{"utc", "Convert to UTC timezone", true},
			{"local", "Convert to local timezone", true},
			{"after", "Whether timestamp is after date", false},
			{"before", "Whether timestamp is before date", false},
			{"since", "TimestampRange from this timestamp", false},
		}
	case "TimestampRange":
		return []templateMethod{
			{"start", "Start timestamp", true},
			{"end", "End timestamp", true},
			{"duration", "Duration as String", true},
		}
	case "Operation":
		return []templateMethod{
			{"current_operation", "Whether this is the current operation", true},
			{"description", "Operation description as String", true},
			{"id", "OperationId of the operation", true},
			{"attributes", "Operation attributes as String", true},
			{"time", "TimestampRange of the operation", true},
			{"user", "User who performed the operation", true},
			{"snapshot", "Whether this is a snapshot operation", true},
			{"workspace_name", "Workspace name for the operation", true},
			{"root", "Whether this is the root operation", true},
			{"parents", "List of parent Operations", true},
		}
	case "OperationId":
		return []templateMethod{
			{"short", "Shortened hex string", false},
		}
	case "CommitRef":
		return []templateMethod{
			{"name", "RefSymbol name of the ref", true},
			{"remote", "Optional remote RefSymbol", true},
			{"present", "Whether the ref is present", true},
			{"conflict", "Whether the ref is in conflict", true},
			{"normal_target", "Normal target Commit if present", true},
			{"removed_targets", "List of removed target Commits (Option entries)", true},
			{"added_targets", "List of added target Commits (Option entries)", true},
			{"tracked", "Whether the ref is tracked", true},
			{"tracking_present", "Whether a tracking ref exists", true},
			{"tracking_ahead_count", "SizeHint of ahead count", true},
			{"tracking_behind_count", "SizeHint of behind count", true},
			{"synced", "Whether tracking is synced", true},
		}
	case "ConfigValue":
		return []templateMethod{
			{"as_boolean", "Convert to Boolean", true},
			{"as_integer", "Convert to Integer", true},
			{"as_string", "Convert to String", true},
			{"as_string_list", "Convert to List of Strings", true},
		}
	case "CryptographicSignature":
		return []templateMethod{
			{"status", "Signature verification status", true},
			{"key", "Key that signed the commit", true},
			{"display", "Display string for the signature", true},
		}
	case "ShortestIdPrefix":
		return []templateMethod{
			{"prefix", "Shortest unique prefix string", true},
			{"rest", "Remaining part of the ID", true},
			{"upper", "Uppercase version of prefix", true},
			{"lower", "Lowercase version of prefix", true},
		}
	case "TreeDiff":
		return []templateMethod{
			{"files", "List of TreeDiffEntry files", true},
			{"color_words", "Color words diff as Template", false},
			{"git", "Git-style diff as Template", false},
			{"stat", "DiffStats for the diff", false},
			{"summary", "Summary of the diff as Template", true},
		}
	case "TreeDiffEntry":
		return []templateMethod{
			{"path", "RepoPath of the file", true},
			{"display_diff_path", "Display path as String", true},
			{"status", "Status as String", true},
			{"status_char", "Status character as String", true},
			{"source", "Source TreeEntry", true},
			{"target", "Target TreeEntry", true},
		}
	case "TreeEntry":
		return []templateMethod{
			{"path", "RepoPath of the file", true},
			{"normal_value", "Resolved value as Option<TreeValue>", true},
			{"removed_values", "List of removed TreeValues (Option entries)", true},
			{"added_values", "List of added TreeValues (Option entries)", true},
			{"conflict", "Whether the file is conflicted", true},
			{"conflict_side_count", "Number of conflict sides", true},
			{"file_type", "File type as String", true},
			{"executable", "Whether the file is executable", true},
		}
	case "TreeValue":
		return []templateMethod{
			{"object_id", "Full hex object ID as String", true},
			{"file_type", "File type as String", true},
			{"executable", "Whether the value is executable", true},
		}
	case "RepoPath":
		return []templateMethod{
			{"absolute", "Absolute filesystem path as FsPath", true},
			{"display", "Display path as String", true},
			{"parent", "Parent directory as Option<RepoPath>", true},
		}
	case "FsPath":
		return []templateMethod{
			{"absolute", "Absolute filesystem path", true},
			{"relative", "Path relative to current working directory", true},
		}
	case "DiffStats":
		return []templateMethod{
			{"files", "List of DiffStatEntry files", true},
			{"total_added", "Total lines added", true},
			{"total_removed", "Total lines removed", true},
		}
	case "DiffStatEntry":
		return []templateMethod{
			{"bytes_delta", "Byte size change", true},
			{"lines_added", "Lines added", true},
			{"lines_removed", "Lines removed", true},
			{"path", "RepoPath of the file", true},
			{"display_diff_path", "Display path as String", true},
			{"status", "Status as String", true},
			{"status_char", "Status character as String", true},
		}
	case "Trailer":
		return []templateMethod{
			{"key", "Trailer key as String", true},
			{"value", "Trailer value as String", true},
		}
	case "WorkspaceRef":
		return []templateMethod{
			{"name", "Workspace name as RefSymbol", true},
			{"current_workspace", "Whether this is the current workspace", true},
			{"target", "Target Commit", true},
			{"root", "Root path as Option<FsPath>", true},
		}
	case "SizeHint":
		return []templateMethod{
			{"lower", "Lower bound as Integer", true},
			{"upper", "Upper bound as Option<Integer>", true},
			{"exact", "Exact value as Option<Integer>", true},
			{"zero", "Whether the count is zero", true},
		}
	case "AnnotationLine":
		return []templateMethod{
			{"commit", "Commit this line belongs to", true},
			{"content", "Line content as ByteString", true},
			{"line_number", "Line number as Integer", true},
			{"original_line_number", "Original line number as Integer", true},
			{"first_line_in_hunk", "Whether this is the first line in a hunk", true},
			{"hunk_index", "0-based hunk index", true},
		}
	case "CommitEvolutionEntry":
		return []templateMethod{
			{"commit", "The Commit", true},
			{"operation", "The Operation", true},
			{"predecessors", "List of predecessor Commits", true},
			{"inter_diff", "Inter-diff as TreeDiff", false},
		}
	case "RegexCaptures":
		return []templateMethod{
			{"len", "Number of capture groups", true},
			{"get", "Capture group by index as ByteString", false},
			{"name", "Capture group by name as ByteString", false},
		}
	case "List":
		return []templateMethod{
			{"len", "Number of items", true},
			{"join", "Join with separator as Template", false},
			{"filter", "Filter items with lambda", false},
			{"map", "Map items with lambda", false},
			{"any", "Whether any item matches lambda", false},
			{"all", "Whether all items match lambda", false},
			{"first", "First item", true},
			{"last", "Last item", true},
			{"get", "Item by index", false},
			{"reverse", "Reversed list", true},
			{"skip", "Skip first N items", false},
			{"take", "Take first N items", false},
		}
	case "AnyList":
		return []templateMethod{
			{"join", "Join with separator as Template", false},
		}
	case "List<Trailer>":
		fallthrough
	default:
		return templateTypeMethodsGeneric(typeName)
	}
}

func templateTypeMethodsGeneric(typeName string) []templateMethod {
	if inner, ok := strings.CutPrefix(typeName, "Option<"); ok {
		inner = strings.TrimSuffix(inner, ">")
		return templateTypeMethods(inner)
	}
	if inner, ok := strings.CutPrefix(typeName, "List<"); ok {
		inner = strings.TrimSuffix(inner, ">")
		listMethods := []templateMethod{
			{"len", "Number of items", true},
			{"join", "Join with separator as Template", false},
			{"filter", "Filter items with lambda", false},
			{"map", "Map items with lambda", false},
			{"any", "Whether any item matches lambda", false},
			{"all", "Whether all items match lambda", false},
			{"first", "First item", true},
			{"last", "Last item", true},
			{"get", "Item by index", false},
			{"reverse", "Reversed list", true},
			{"skip", "Skip first N items", false},
			{"take", "Take first N items", false},
		}
		switch inner {
		case "Trailer":
			listMethods = append(listMethods, templateMethod{"contains_key", "Whether list contains key", false})
		}
		return listMethods
	}
	return nil
}

func actionForTemplatePatternValue(ctx *template.CompletionContext) carapace.Action {
	switch ctx.PatternName {
	case "exact", "exact-i", "substring", "substring-i", "glob", "glob-i", "regex", "regex-i":
		return ActionStringPatterns().Suffix(":").NoSpace()
	default:
		return carapace.ActionValues()
	}
}
