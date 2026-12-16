package template

// ParseForCompletion parses a partial template expression and returns a
// CompletionContext describing what is expected at the end of the input.
// The optional selfType configures the top-level self type (default: Commit).
// It uses the built-in vocabulary for jj's template language.
func ParseForCompletion(input string, selfType ...string) *CompletionContext {
	return ParseForCompletionDialect(input, jjVocabulary(), selfType...)
}

// ParseForCompletionDialect parses a partial template expression with a custom
// vocabulary and returns a CompletionContext describing what is expected at
// the end of the input. The optional selfType configures the top-level self
// type (default: Commit). A nil vocabulary falls back to the built-in one.
func ParseForCompletionDialect(input string, vocab *Vocabulary, selfType ...string) *CompletionContext {
	if vocab == nil {
		vocab = jjVocabulary()
	}
	self := "Commit"
	if len(selfType) > 0 && selfType[0] != "" {
		self = selfType[0]
	}

	cursor := len(input)
	p := &compParser{
		input:        input,
		pos:          0,
		cursor:       cursor,
		ctx:          &CompletionContext{},
		vocab:        vocab,
		selfType:     self,
		selfKeywords: vocab.SelfKeywordsOf(self),
	}
	p.skipWS()
	p.parseTemplateComp()
	if len(p.ctx.ExpectedTokens) == 0 {
		p.ctx.ExpectedTokens = append(p.ctx.ExpectedTokens, ExpectedExpression)
	}
	p.ctx.ExpectedTokens = dedupTokens(p.ctx.ExpectedTokens)
	p.ctx.ValidOperators = dedupOperators(p.ctx.ValidOperators)
	// For zero-arg functions, only ) is valid — remove Expression, Operator, Comma, and Equals
	if p.ctx.Function != nil && p.ctx.Function.IsZeroArg {
		filtered := make([]ExpectedToken, 0, len(p.ctx.ExpectedTokens))
		for _, t := range p.ctx.ExpectedTokens {
			if t == ExpectedExpression || t == ExpectedOperator || t == ExpectedComma || t == ExpectedEquals {
				continue
			}
			filtered = append(filtered, t)
		}
		p.ctx.ExpectedTokens = filtered
		p.ctx.ValidOperators = nil
	}
	return p.ctx
}

type compParser struct {
	input             string
	pos               int
	cursor            int
	ctx               *CompletionContext
	consumed          bool
	afterOperator     bool
	funcStack         []*funcParseState
	innermostFunc     *FunctionContext
	currentType       string
	lambdaParamTypes  map[string]string
	pendingLambdaType string
	selfType          string
	selfKeywords      map[string]string
	vocab             *Vocabulary
}

type funcParseState struct {
	name        string
	args        []*Expression
	keywordArgs []KeywordArg
	argIndex    int
	isMethod    bool
	methodObj   *Expression
}
