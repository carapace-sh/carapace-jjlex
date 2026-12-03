package template

import "strings"

// methodReturnType returns the template type returned by calling method on the given type.
// Returns empty string if the type or method is unknown.
// Handles Option<T> by delegating to the inner type's methods.
// Handles List<T> by delegating to the generic List type's methods.
func methodReturnType(typeName, methodName string) string {
	if m, ok := typeMethods[typeName]; ok {
		if method, ok := m[methodName]; ok {
			return method.Return
		}
	}
	// Option<T> delegates methods to T
	if inner, ok := strings.CutPrefix(typeName, "Option<"); ok {
		inner = strings.TrimSuffix(inner, ">")
		return methodReturnType(inner, methodName)
	}
	// List-like types delegate to the generic List methods.
	if inner, ok := listTypeElement(typeName); ok {
		switch methodName {
		case "reverse", "skip", "take":
			if inner == "" {
				return "List"
			}
			return "List<" + inner + ">"
		case "first", "last", "get":
			if inner != "" {
				// get/first/last return Option<T>
				return "Option<" + inner + ">"
			}
		}
		if method, ok := typeMethods["List"][methodName]; ok && method.Return != "" {
			return method.Return
		}
	}
	return ""
}

// listTypeElement returns the element type of a list-like type name.
func listTypeElement(typeName string) (string, bool) {
	if inner, ok := strings.CutPrefix(typeName, "List<"); ok {
		return strings.TrimSuffix(inner, ">"), true
	}
	switch typeName {
	case "ByteStringList":
		return "ByteString", true
	case "StringList":
		return "String", true
	case "List", "AnyList":
		return "", true
	}
	return "", false
}

// globalFunctionReturnType returns the template type returned by a global function.
// Returns empty string if the function is unknown.
func globalFunctionReturnType(funcName string) string {
	return globalFuncTypes[funcName]
}

// isLambdaListMethod returns true if the given method on a list type
// takes a lambda parameter whose type is the list's element type.
func isLambdaListMethod(methodName string) bool {
	switch methodName {
	case "map", "filter", "any", "all":
		return true
	}
	return false
}

// listElementType extracts the element type from a list type name.
// For example, "List<Commit>" returns "Commit".
// Returns empty string for unparameterized list types like "AnyList".
func listElementType(typeName string) string {
	if inner, ok := strings.CutPrefix(typeName, "List<"); ok {
		return strings.TrimSuffix(inner, ">")
	}
	// ByteStringList and StringList are unparameterized lists
	// whose element types are ByteString and String respectively.
	switch typeName {
	case "ByteStringList":
		return "ByteString"
	case "StringList":
		return "String"
	}
	return ""
}

// templateMethod describes a template method's return type and arity.
type templateMethod struct {
	Return string
	NoArgs bool
}

// typeMethods maps type names to their method metadata.
var typeMethods = map[string]map[string]templateMethod{
	"AnnotationLine": {
		"commit":               {Return: "Commit", NoArgs: true},
		"content":              {Return: "ByteString", NoArgs: true},
		"line_number":          {Return: "Integer", NoArgs: true},
		"original_line_number": {Return: "Integer", NoArgs: true},
		"first_line_in_hunk":   {Return: "Boolean", NoArgs: true},
		"hunk_index":           {Return: "Integer", NoArgs: true},
	},
	"AnyList": {
		"join": {Return: "Template", NoArgs: true},
	},
	"ByteString": {
		"len":           {Return: "Integer", NoArgs: true},
		"contains":      {Return: "Boolean", NoArgs: true},
		"match":         {Return: "ByteString", NoArgs: true},
		"starts_with":   {Return: "Boolean", NoArgs: true},
		"ends_with":     {Return: "Boolean", NoArgs: true},
		"remove_prefix": {Return: "ByteString", NoArgs: true},
		"remove_suffix": {Return: "ByteString", NoArgs: true},
		"trim":          {Return: "ByteString", NoArgs: true},
		"trim_start":    {Return: "ByteString", NoArgs: true},
		"trim_end":      {Return: "ByteString", NoArgs: true},
		"substr":        {Return: "ByteString", NoArgs: true},
		"first_line":    {Return: "ByteString", NoArgs: true},
		"lines":         {Return: "List<ByteString>", NoArgs: true},
		"split":         {Return: "List<ByteString>", NoArgs: true},
		"replace":       {Return: "ByteString", NoArgs: true},
		"upper":         {Return: "ByteString", NoArgs: true},
		"lower":         {Return: "ByteString", NoArgs: true},
	},
	"ChangeId": {
		"normal_hex": {Return: "String", NoArgs: true},
		"short":      {Return: "String", NoArgs: true},
		"shortest":   {Return: "ShortestIdPrefix", NoArgs: true},
	},
	"Commit": {
		"description":          {Return: "String", NoArgs: true},
		"trailers":             {Return: "List<Trailer>", NoArgs: true},
		"change_id":            {Return: "ChangeId", NoArgs: true},
		"commit_id":            {Return: "CommitId", NoArgs: true},
		"parents":              {Return: "List<Commit>", NoArgs: true},
		"author":               {Return: "Signature", NoArgs: true},
		"committer":            {Return: "Signature", NoArgs: true},
		"signature":            {Return: "Option<CryptographicSignature>", NoArgs: true},
		"mine":                 {Return: "Boolean", NoArgs: true},
		"working_copies":       {Return: "List<WorkspaceRef>", NoArgs: true},
		"current_working_copy": {Return: "Boolean", NoArgs: true},
		"bookmarks":            {Return: "List<CommitRef>", NoArgs: true},
		"local_bookmarks":      {Return: "List<CommitRef>", NoArgs: true},
		"remote_bookmarks":     {Return: "List<CommitRef>", NoArgs: true},
		"tags":                 {Return: "List<CommitRef>", NoArgs: true},
		"local_tags":           {Return: "List<CommitRef>", NoArgs: true},
		"remote_tags":          {Return: "List<CommitRef>", NoArgs: true},
		"divergent":            {Return: "Boolean", NoArgs: true},
		"hidden":               {Return: "Boolean", NoArgs: true},
		"change_offset":        {Return: "Option<Integer>", NoArgs: true},
		"immutable":            {Return: "Boolean", NoArgs: true},
		"contained_in":         {Return: "Boolean", NoArgs: true},
		"conflict":             {Return: "Boolean", NoArgs: true},
		"empty":                {Return: "Boolean", NoArgs: true},
		"diff":                 {Return: "TreeDiff", NoArgs: true},
		"files":                {Return: "List<TreeEntry>", NoArgs: true},
		"conflicted_files":     {Return: "List<TreeEntry>", NoArgs: true},
		"root":                 {Return: "Boolean", NoArgs: true},
	},
	"CommitEvolutionEntry": {
		"commit":       {Return: "Commit", NoArgs: true},
		"operation":    {Return: "Operation", NoArgs: true},
		"predecessors": {Return: "List<Commit>", NoArgs: true},
		"inter_diff":   {Return: "TreeDiff", NoArgs: true},
	},
	"CommitId": {
		"short":    {Return: "String", NoArgs: true},
		"shortest": {Return: "ShortestIdPrefix", NoArgs: true},
	},
	"CommitRef": {
		"name":                  {Return: "RefSymbol", NoArgs: true},
		"remote":                {Return: "Option<RefSymbol>", NoArgs: true},
		"present":               {Return: "Boolean", NoArgs: true},
		"conflict":              {Return: "Boolean", NoArgs: true},
		"normal_target":         {Return: "Option<Commit>", NoArgs: true},
		"removed_targets":       {Return: "List<Option<Commit>>", NoArgs: true},
		"added_targets":         {Return: "List<Option<Commit>>", NoArgs: true},
		"tracked":               {Return: "Boolean", NoArgs: true},
		"tracking_present":      {Return: "Boolean", NoArgs: true},
		"tracking_ahead_count":  {Return: "SizeHint", NoArgs: true},
		"tracking_behind_count": {Return: "SizeHint", NoArgs: true},
		"synced":                {Return: "Boolean", NoArgs: true},
	},
	"ConfigValue": {
		"as_boolean":     {Return: "Boolean", NoArgs: true},
		"as_integer":     {Return: "Integer", NoArgs: true},
		"as_string":      {Return: "String", NoArgs: true},
		"as_string_list": {Return: "List<String>", NoArgs: true},
	},
	"CryptographicSignature": {
		"status":  {Return: "String", NoArgs: true},
		"key":     {Return: "String", NoArgs: true},
		"display": {Return: "String", NoArgs: true},
	},
	"DiffStatEntry": {
		"bytes_delta":       {Return: "Integer", NoArgs: true},
		"lines_added":       {Return: "Integer", NoArgs: true},
		"lines_removed":     {Return: "Integer", NoArgs: true},
		"path":              {Return: "RepoPath", NoArgs: true},
		"display_diff_path": {Return: "String", NoArgs: true},
		"status":            {Return: "String", NoArgs: true},
		"status_char":       {Return: "String", NoArgs: true},
	},
	"DiffStats": {
		"files":         {Return: "List<DiffStatEntry>", NoArgs: true},
		"total_added":   {Return: "Integer", NoArgs: true},
		"total_removed": {Return: "Integer", NoArgs: true},
	},
	"Email": {
		"local":  {Return: "String", NoArgs: true},
		"domain": {Return: "String", NoArgs: true},
	},
	"FsPath": {
		"absolute": {Return: "FsPath", NoArgs: true},
		"relative": {Return: "FsPath", NoArgs: true},
	},
	"List": {
		"len":     {Return: "Integer", NoArgs: true},
		"join":    {Return: "Template", NoArgs: true},
		"filter":  {Return: "List", NoArgs: true},
		"map":     {Return: "AnyList", NoArgs: true},
		"any":     {Return: "Boolean", NoArgs: true},
		"all":     {Return: "Boolean", NoArgs: true},
		"first":   {Return: "", NoArgs: true},
		"last":    {Return: "", NoArgs: true},
		"get":     {Return: "", NoArgs: true},
		"reverse": {Return: "List", NoArgs: true},
		"skip":    {Return: "List", NoArgs: true},
		"take":    {Return: "List", NoArgs: true},
	},
	"List<Trailer>": {
		"contains_key": {Return: "Boolean", NoArgs: true},
	},
	"Operation": {
		"current_operation": {Return: "Boolean", NoArgs: true},
		"description":       {Return: "String", NoArgs: true},
		"id":                {Return: "OperationId", NoArgs: true},
		"attributes":        {Return: "String", NoArgs: true},
		"time":              {Return: "TimestampRange", NoArgs: true},
		"user":              {Return: "String", NoArgs: true},
		"snapshot":          {Return: "Boolean", NoArgs: true},
		"workspace_name":    {Return: "String", NoArgs: true},
		"root":              {Return: "Boolean", NoArgs: true},
		"parents":           {Return: "List<Operation>", NoArgs: true},
	},
	"OperationId": {
		"short": {Return: "String", NoArgs: true},
	},
	"RegexCaptures": {
		"len":  {Return: "Integer", NoArgs: true},
		"get":  {Return: "ByteString", NoArgs: true},
		"name": {Return: "ByteString", NoArgs: true},
	},
	"RepoPath": {
		"absolute": {Return: "FsPath", NoArgs: true},
		"display":  {Return: "String", NoArgs: true},
		"parent":   {Return: "Option<RepoPath>", NoArgs: true},
	},
	"ShortestIdPrefix": {
		"prefix": {Return: "String", NoArgs: true},
		"rest":   {Return: "String", NoArgs: true},
		"upper":  {Return: "ShortestIdPrefix", NoArgs: true},
		"lower":  {Return: "ShortestIdPrefix", NoArgs: true},
	},
	"Signature": {
		"name":      {Return: "String", NoArgs: true},
		"email":     {Return: "Email", NoArgs: true},
		"timestamp": {Return: "Timestamp", NoArgs: true},
	},
	"SizeHint": {
		"lower": {Return: "Integer", NoArgs: true},
		"upper": {Return: "Option<Integer>", NoArgs: true},
		"exact": {Return: "Option<Integer>", NoArgs: true},
		"zero":  {Return: "Boolean", NoArgs: true},
	},
	"String": {
		"len":           {Return: "Integer", NoArgs: true},
		"contains":      {Return: "Boolean", NoArgs: true},
		"match":         {Return: "String", NoArgs: true},
		"starts_with":   {Return: "Boolean", NoArgs: true},
		"ends_with":     {Return: "Boolean", NoArgs: true},
		"remove_prefix": {Return: "String", NoArgs: true},
		"remove_suffix": {Return: "String", NoArgs: true},
		"trim":          {Return: "String", NoArgs: true},
		"trim_start":    {Return: "String", NoArgs: true},
		"trim_end":      {Return: "String", NoArgs: true},
		"substr":        {Return: "String", NoArgs: true},
		"first_line":    {Return: "String", NoArgs: true},
		"lines":         {Return: "List<String>", NoArgs: true},
		"split":         {Return: "List<String>", NoArgs: true},
		"replace":       {Return: "String", NoArgs: true},
		"upper":         {Return: "String", NoArgs: true},
		"lower":         {Return: "String", NoArgs: true},
		"escape_json":   {Return: "String", NoArgs: true},
	},
	"Timestamp": {
		"ago":    {Return: "String", NoArgs: true},
		"format": {Return: "String", NoArgs: true},
		"utc":    {Return: "Timestamp", NoArgs: true},
		"local":  {Return: "Timestamp", NoArgs: true},
		"after":  {Return: "Boolean", NoArgs: true},
		"before": {Return: "Boolean", NoArgs: true},
		"since":  {Return: "TimestampRange", NoArgs: true},
	},
	"TimestampRange": {
		"start":    {Return: "Timestamp", NoArgs: true},
		"end":      {Return: "Timestamp", NoArgs: true},
		"duration": {Return: "String", NoArgs: true},
	},
	"Trailer": {
		"key":   {Return: "String", NoArgs: true},
		"value": {Return: "String", NoArgs: true},
	},
	"TreeDiff": {
		"files":       {Return: "List<TreeDiffEntry>", NoArgs: true},
		"color_words": {Return: "Template", NoArgs: true},
		"git":         {Return: "Template", NoArgs: true},
		"stat":        {Return: "DiffStats", NoArgs: true},
		"summary":     {Return: "Template", NoArgs: true},
	},
	"TreeDiffEntry": {
		"path":              {Return: "RepoPath", NoArgs: true},
		"display_diff_path": {Return: "String", NoArgs: true},
		"status":            {Return: "String", NoArgs: true},
		"status_char":       {Return: "String", NoArgs: true},
		"source":            {Return: "TreeEntry", NoArgs: true},
		"target":            {Return: "TreeEntry", NoArgs: true},
	},
	"TreeEntry": {
		"path":                {Return: "RepoPath", NoArgs: true},
		"normal_value":        {Return: "Option<TreeValue>", NoArgs: true},
		"removed_values":      {Return: "List<Option<TreeValue>>", NoArgs: true},
		"added_values":        {Return: "List<Option<TreeValue>>", NoArgs: true},
		"conflict":            {Return: "Boolean", NoArgs: true},
		"conflict_side_count": {Return: "Integer", NoArgs: true},
		"file_type":           {Return: "String", NoArgs: true},
		"executable":          {Return: "Boolean", NoArgs: true},
	},
	"TreeValue": {
		"object_id":  {Return: "String", NoArgs: true},
		"file_type":  {Return: "String", NoArgs: true},
		"executable": {Return: "Boolean", NoArgs: true},
	},
	"WorkspaceRef": {
		"name":              {Return: "RefSymbol", NoArgs: true},
		"current_workspace": {Return: "Boolean", NoArgs: true},
		"target":            {Return: "Commit", NoArgs: true},
		"root":              {Return: "Option<FsPath>", NoArgs: true},
	},
}

// globalFuncTypes maps global function names to their return types.
var globalFuncTypes = map[string]string{
	"fill":                "Template",
	"indent":              "Template",
	"pad_start":           "Template",
	"pad_end":             "Template",
	"pad_centered":        "Template",
	"truncate_start":      "Template",
	"truncate_end":        "Template",
	"hash":                "String",
	"label":               "Template",
	"hyperlink":           "Template",
	"raw_escape_sequence": "Template",
	"stringify":           "String",
	"json":                "String",
	"if":                  "",
	"try":                 "",
	"coalesce":            "Template",
	"concat":              "Template",
	"join":                "Template",
	"separate":            "Template",
	"surround":            "Template",
	"config":              "Option<ConfigValue>",
	"revset":              "List<Commit>",
	"git_web_url":         "String",
	"replace":             "Template",
	"with":                "",
}

// commitKeywords maps Commit zero-arg method names to their return types.
// These are available as top-level keywords in commit templates (e.g. `description`
// is equivalent to `self.description()`).
var commitKeywords = map[string]string{
	"description":          "String",
	"trailers":             "List<Trailer>",
	"change_id":            "ChangeId",
	"commit_id":            "CommitId",
	"parents":              "List<Commit>",
	"author":               "Signature",
	"committer":            "Signature",
	"signature":            "Option<CryptographicSignature>",
	"mine":                 "Boolean",
	"working_copies":       "List<WorkspaceRef>",
	"current_working_copy": "Boolean",
	"bookmarks":            "List<CommitRef>",
	"local_bookmarks":      "List<CommitRef>",
	"remote_bookmarks":     "List<CommitRef>",
	"tags":                 "List<CommitRef>",
	"local_tags":           "List<CommitRef>",
	"remote_tags":          "List<CommitRef>",
	"divergent":            "Boolean",
	"hidden":               "Boolean",
	"change_offset":        "Option<Integer>",
	"immutable":            "Boolean",
	"conflict":             "Boolean",
	"empty":                "Boolean",
	"root":                 "Boolean",
}

// SelfKeywords returns the zero-arg keyword methods available for a template
// self type. These correspond to 0-arg methods that can be used as top-level
// keywords (e.g. `name` in a WorkspaceRef template is equivalent to `self.name()`).
//
// List-returning methods are excluded to match jj's template keyword behavior.
func SelfKeywords(typeName string) map[string]string {
	if typeName == "" {
		typeName = "Commit"
	}
	if keywords, ok := selfKeywords[typeName]; ok {
		return keywords
	}

	methods, ok := typeMethods[typeName]
	if !ok {
		return nil
	}

	keywords := make(map[string]string)
	for name, method := range methods {
		if method.NoArgs && isTemplateKeywordReturn(method.Return) {
			keywords[name] = method.Return
		}
	}
	if len(keywords) == 0 {
		return nil
	}
	return keywords
}

func isTemplateKeywordReturn(ret string) bool {
	if ret == "" {
		return false
	}
	if _, ok := listTypeElement(ret); ok {
		return false
	}
	return true
}

// selfKeywords contains curated/template-specific keyword sets where the
// generic 0-arg method derivation is not sufficient.
var selfKeywords = map[string]map[string]string{
	"Commit": commitKeywords,
}
