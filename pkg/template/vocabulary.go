package template

import "strings"

// Method describes a method's return type and arity.
type Method struct {
	// Return is the template type name the method returns
	// (e.g. "String", "List<Commit>", "Option<Integer>", "" for Template).
	Return string
	// NoArgs is true when the method takes no arguments.
	NoArgs bool
}

// Vocabulary supplies the dialect-specific knowledge the completion parser
// needs: the type graph of method calls, the top-level self keywords, and the
// return types of global functions. The built-in vocabulary covers jj's
// template language; other dialects (e.g. tangled) can provide their own via
// ParseForCompletionDialect.
//
// Type names must follow the built-in shape: the `Option<T>` and `List<T>`
// wrappers (plus the bare `List`, `AnyList`, `StringList`, `ByteStringList`
// aliases) delegate as in the built-in vocabulary, and `first`, `last`, and
// `get` always return `Option<T>` for a typed `List<T>` regardless of the
// declared method entry.
type Vocabulary struct {
	// TypeMethods maps a type name to its methods. List<T>, Option<T> and
	// unknown types delegate as in the built-in vocabulary.
	TypeMethods map[string]map[string]Method
	// SelfKeywords optionally maps a self type to its top-level keywords
	// (name to return type). When absent, the zero-arg non-List-returning
	// methods of the type are derived as keywords.
	SelfKeywords map[string]map[string]string
	// GlobalFuncTypes maps a global function name to its return type.
	GlobalFuncTypes map[string]string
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

func (v *Vocabulary) methodReturnType(typeName, methodName string) string {
	if m, ok := v.TypeMethods[typeName]; ok {
		if method, ok := m[methodName]; ok {
			return method.Return
		}
	}
	// Option<T> delegates methods to T
	if inner, ok := strings.CutPrefix(typeName, "Option<"); ok {
		inner = strings.TrimSuffix(inner, ">")
		return v.methodReturnType(inner, methodName)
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
		if method, ok := v.TypeMethods["List"][methodName]; ok && method.Return != "" {
			return method.Return
		}
	}
	return ""
}

func (v *Vocabulary) globalFunctionReturnType(funcName string) string {
	return v.GlobalFuncTypes[funcName]
}

// selfKeywords returns the zero-arg keyword methods available for a template
// self type (e.g. `name` in a WorkspaceRef template is equivalent to
// `self.name()`).
func (v *Vocabulary) selfKeywords(typeName string) map[string]string {
	if typeName == "" {
		typeName = "Commit"
	}
	if keywords, ok := v.SelfKeywords[typeName]; ok {
		return keywords
	}

	methods, ok := v.TypeMethods[typeName]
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

// jjVocabulary returns the built-in vocabulary for jj's template language.
func jjVocabulary() *Vocabulary {
	return &Vocabulary{
		TypeMethods:     typeMethods,
		SelfKeywords:    selfKeywords,
		GlobalFuncTypes: globalFuncTypes,
	}
}
