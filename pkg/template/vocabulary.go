package template

import (
	"fmt"
	"strings"
)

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

// SelfKeywordsOf returns the zero-arg keyword methods available for a
// template self type (e.g. `name` in a WorkspaceRef template is equivalent
// to `self.name()`). Falls back to deriving keywords from the type's
// zero-arg, non-List-returning methods when no curated set exists.
func (v *Vocabulary) SelfKeywordsOf(typeName string) map[string]string {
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

// knownType reports whether a type name is resolvable in the vocabulary:
// a primitive, a TypeMethods entry, or Option<T>/List<T> over a resolvable
// type.
func (v *Vocabulary) knownType(typeName string) bool {
	switch typeName {
	case "", "String", "Boolean", "Integer", "Template", "RefSymbol":
		// RefSymbol is jj's symbol type; it has no methods (leaf type).
		return true
	}
	if _, ok := v.TypeMethods[typeName]; ok {
		return true
	}
	if inner, ok := strings.CutPrefix(typeName, "Option<"); ok {
		return v.knownType(strings.TrimSuffix(inner, ">"))
	}
	if inner, ok := listTypeElement(typeName); ok {
		return inner == "" || v.knownType(inner)
	}
	return false
}

// CheckVocabulary reports internal inconsistencies of a vocabulary: return
// types referencing types that the vocabulary cannot resolve, and curated
// self keywords without a matching zero-arg method. An empty result means
// the vocabulary is self-consistent; it says nothing about whether it
// matches the actual dialect.
func CheckVocabulary(v *Vocabulary) []error {
	var errs []error
	if v == nil {
		return []error{fmt.Errorf("vocabulary is nil")}
	}

	checkReturn := func(where, ret string) {
		if !v.knownType(ret) {
			errs = append(errs, fmt.Errorf("%s: unresolvable return type %q", where, ret))
		}
	}

	for typeName, methods := range v.TypeMethods {
		for name, method := range methods {
			checkReturn(fmt.Sprintf("method %s.%s", typeName, name), method.Return)
		}
	}
	for name, ret := range v.GlobalFuncTypes {
		checkReturn(fmt.Sprintf("global function %s", name), ret)
	}
	for selfType, keywords := range v.SelfKeywords {
		methods := v.TypeMethods[selfType]
		for name, ret := range keywords {
			checkReturn(fmt.Sprintf("self keyword %s.%s", selfType, name), ret)
			if methods != nil {
				if method, ok := methods[name]; ok {
					if method.Return != ret {
						errs = append(errs, fmt.Errorf(
							"self keyword %s.%s returns %q but method returns %q",
							selfType, name, ret, method.Return))
					}
					if !method.NoArgs {
						errs = append(errs, fmt.Errorf(
							"self keyword %s.%s refers to a method that takes arguments", selfType, name))
					}
				} else {
					errs = append(errs, fmt.Errorf(
						"self keyword %s.%s has no matching method", selfType, name))
				}
			}
		}
	}
	return errs
}
