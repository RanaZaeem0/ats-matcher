package tokenizer

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Document represents a pre-processed, immutable text payload ready for concurrent analyzers.
type Document struct {
	RawText        string
	NormalizedText string
	Lines          []string
	Tokens         []string
	FilteredTokens []string
	TokenFreq      map[string]int
	UniqueTokens   map[string]struct{}
	Bigrams        []string
	BigramSet      map[string]struct{}
	WordCount      int
}

var (
	whitespaceRe = regexp.MustCompile(`\s+`)
	// Matches tech-aware tokens such as c++, c#, node.js, ci/cd, a/b, 99.9%, $100k.
	tokenSplitRe = regexp.MustCompile(`[^\p{L}\p{N}+#./_-]+`)
)

// stopWords contains common English and boilerplate recruiting words excluded from keyword matching.
var stopWords = map[string]struct{}{
	"a": {}, "an": {}, "and": {}, "are": {}, "as": {}, "at": {}, "be": {}, "been": {},
	"being": {}, "but": {}, "by": {}, "can": {}, "could": {}, "did": {}, "do": {},
	"does": {}, "doing": {}, "done": {}, "for": {}, "from": {}, "had": {}, "has": {},
	"have": {}, "having": {}, "he": {}, "her": {}, "here": {}, "hers": {}, "him": {},
	"his": {}, "how": {}, "i": {}, "if": {}, "in": {}, "into": {}, "is": {}, "it": {},
	"its": {}, "just": {}, "may": {}, "me": {}, "more": {}, "most": {}, "must": {},
	"my": {}, "no": {}, "nor": {}, "not": {}, "of": {}, "on": {}, "only": {}, "or": {},
	"other": {}, "our": {}, "ours": {}, "out": {}, "over": {}, "own": {}, "same": {},
	"she": {}, "should": {}, "so": {}, "some": {}, "such": {}, "than": {}, "that": {},
	"the": {}, "their": {}, "theirs": {}, "them": {}, "then": {}, "there": {}, "these": {},
	"they": {}, "this": {}, "those": {}, "through": {}, "to": {}, "too": {}, "under": {},
	"until": {}, "up": {}, "very": {}, "was": {}, "we": {}, "were": {}, "what": {},
	"when": {}, "where": {}, "which": {}, "while": {}, "who": {}, "whom": {}, "why": {},
	"will": {}, "with": {}, "would": {}, "you": {}, "your": {}, "yours": {},
	// Common JD / resume filler terms
	"about": {}, "above": {}, "across": {}, "after": {}, "all": {}, "also": {}, "any": {},
	"ability": {}, "able": {}, "including": {}, "looking": {}, "minimum": {}, "preferred": {},
	"required": {}, "requirements": {}, "responsibilities": {}, "role": {}, "strong": {},
	"team": {}, "work": {}, "working": {}, "years": {}, "year": {}, "experience": {},
	"using": {}, "use": {}, "used": {}, "well": {}, "within": {}, "plus": {}, "etc": {},
	"including.": {}, "ensure": {}, "help": {}, "join": {}, "company": {}, "position": {},
	"candidate": {}, "ideal": {}, "excellent": {}, "good": {}, "great": {}, "high": {},
	"new": {}, "one": {}, "two": {}, "three": {}, "per": {}, "via": {},
}

// IsStopWord reports whether a normalized token is a stop word.
func IsStopWord(token string) bool {
	_, ok := stopWords[token]
	return ok
}

// Parse normalizes raw input text into an immutable Document safe for concurrent read access.
func Parse(raw string) Document {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Document{
			RawText:      raw,
			TokenFreq:    map[string]int{},
			UniqueTokens: map[string]struct{}{},
			BigramSet:    map[string]struct{}{},
		}
	}

	rawLines := strings.Split(strings.ReplaceAll(trimmed, "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		cleanLine := strings.TrimSpace(l)
		if cleanLine != "" {
			lines = append(lines, cleanLine)
		}
	}

	normalized := strings.ToLower(trimmed)
	normalized = whitespaceRe.ReplaceAllString(normalized, " ")

	rawFields := strings.Fields(normalized)
	tokens := make([]string, 0, len(rawFields))
	filtered := make([]string, 0, len(rawFields))
	freq := make(map[string]int, len(rawFields))
	unique := make(map[string]struct{}, len(rawFields))

	for _, field := range rawFields {
		// Split on punctuation that isn't part of tech tokens, while keeping composite tokens intact.
		parts := tokenSplitRe.Split(field, -1)
		for _, part := range parts {
			tok := NormalizeToken(part)
			if tok == "" {
				continue
			}
			tokens = append(tokens, tok)
			if !IsStopWord(tok) && (len(tok) > 1 || tok == "r" || tok == "c") {
				filtered = append(filtered, tok)
				freq[tok]++
				unique[tok] = struct{}{}
			}
		}
	}

	bigrams := ExtractNGrams(filtered, 2)
	bigramSet := make(map[string]struct{}, len(bigrams))
	for _, bg := range bigrams {
		bigramSet[bg] = struct{}{}
	}

	return Document{
		RawText:        raw,
		NormalizedText: normalized,
		Lines:          lines,
		Tokens:         tokens,
		FilteredTokens: filtered,
		TokenFreq:      freq,
		UniqueTokens:   unique,
		Bigrams:        bigrams,
		BigramSet:      bigramSet,
		WordCount:      len(tokens),
	}
}

// NormalizeToken cleans leading/trailing punctuation while preserving meaningful tech tokens like c++, c#, node.js, ci/cd.
func NormalizeToken(tok string) string {
	tok = strings.ToLower(strings.TrimSpace(tok))
	if tok == "" {
		return ""
	}
	// Strip leading non-alphanumeric characters.
	tok = strings.TrimLeftFunc(tok, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	// Strip trailing punctuation except '+' and '#' (for C++, C#, F#).
	tok = strings.TrimRightFunc(tok, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '#'
	})
	// Reject pure numbers or single stray punctuation.
	hasLetterOrDigit := false
	hasLetter := false
	for _, r := range tok {
		if unicode.IsLetter(r) {
			hasLetter = true
			hasLetterOrDigit = true
		} else if unicode.IsDigit(r) {
			hasLetterOrDigit = true
		}
	}
	if !hasLetterOrDigit || !hasLetter {
		return ""
	}
	return tok
}

// ExtractNGrams builds contiguous n-gram phrases from a slice of tokens.
func ExtractNGrams(tokens []string, n int) []string {
	if n <= 0 || len(tokens) < n {
		return nil
	}
	grams := make([]string, 0, len(tokens)-n+1)
	for i := 0; i <= len(tokens)-n; i++ {
		grams = append(grams, strings.Join(tokens[i:i+n], " "))
	}
	return grams
}

type tokenCount struct {
	token string
	count int
}

// ExtractTopKeywords returns the highest-frequency filtered tokens sorted deterministically.
func ExtractTopKeywords(doc Document, limit int) []string {
	if len(doc.TokenFreq) == 0 || limit <= 0 {
		return nil
	}
	items := make([]tokenCount, 0, len(doc.TokenFreq))
	for tok, cnt := range doc.TokenFreq {
		if len(tok) < 2 && tok != "r" && tok != "c" {
			continue
		}
		items = append(items, tokenCount{token: tok, count: cnt})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].token < items[j].token
	})
	if limit > len(items) {
		limit = len(items)
	}
	out := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, items[i].token)
	}
	return out
}

// LevenshteinDistance computes the edit distance between two lowercase strings.
func LevenshteinDistance(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			ins := curr[j-1] + 1
			del := prev[j] + 1
			sub := prev[j-1] + cost
			m := ins
			if del < m {
				m = del
			}
			if sub < m {
				m = sub
			}
			curr[j] = m
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

// FuzzyMatch returns the closest candidate within maxDist (or simple plural/stem equivalence).
func FuzzyMatch(target string, candidates []string, maxDist int) (string, bool) {
	if target == "" || len(candidates) == 0 {
		return "", false
	}
	best := ""
	bestDist := maxDist + 1
	for _, cand := range candidates {
		if cand == target {
			return cand, true
		}
		// Simple plural/verb-inflection match for tokens of length >= 4
		if len(target) >= 4 && len(cand) >= 4 {
			if cand == target+"s" || target == cand+"s" ||
				cand == target+"es" || target == cand+"es" ||
				cand == target+"ed" || target == cand+"ed" ||
				cand == target+"ing" || target == cand+"ing" {
				return cand, true
			}
		}
		// Bounded edit distance only for longer words to prevent false positives on short acronyms (e.g. go vs io).
		if len(target) >= 5 && len(cand) >= 5 && maxDist > 0 {
			d := LevenshteinDistance(target, cand)
			if d <= maxDist && d < bestDist {
				best = cand
				bestDist = d
			}
		}
	}
	if best != "" {
		return best, true
	}
	return "", false
}
