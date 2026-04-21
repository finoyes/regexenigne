
package regexengine

import "fmt"

// Regex represents a compiled regular expression
type Regex struct {
	pattern string
	nfa     *NFA
	matcher *Matcher
}

// Compile compiles a regex pattern into a Regex object
func Compile(pattern string) (*Regex, error) {
	// Tokenize
	lexer := NewLexer(pattern)
	tokens := lexer.Tokenize()

	// Parse
	parser := NewParser(tokens)
	ast, err := parser.Parse()
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// Compile to NFA
	compiler := NewCompiler()
	nfa := compiler.Compile(ast)

	// Set end state as match state
	nfa.End.Type = StateMatch

	return &Regex{
		pattern: pattern,
		nfa:     nfa,
		matcher: NewMatcher(nfa),
	}, nil
}

// MustCompile compiles a regex pattern and panics on error
func MustCompile(pattern string) *Regex {
	re, err := Compile(pattern)
	if err != nil {
		panic(err)
	}
	return re
}

// Match checks if the entire input matches the pattern
func (r *Regex) Match(input string) bool {
	return r.matcher.Match(input)
}

// MatchPartial checks if any part of the input matches the pattern
func (r *Regex) MatchPartial(input string) bool {
	return r.matcher.MatchPartial(input)
}

// Find returns the first match in the input
func (r *Regex) Find(input string) (string, bool) {
	start, end, found := r.matcher.Find(input)
	if !found {
		return "", false
	}
	runes := []rune(input)
	return string(runes[start:end]), true
}

// FindIndex returns the start and end indices of the first match
func (r *Regex) FindIndex(input string) (int, int, bool) {
	return r.matcher.Find(input)
}

// FindAll returns all non-overlapping matches
func (r *Regex) FindAll(input string) []string {
	matches := r.matcher.FindAll(input)
	result := make([]string, len(matches))
	for i, m := range matches {
		result[i] = m.Text
	}
	return result
}

// FindAllIndex returns indices of all non-overlapping matches
func (r *Regex) FindAllIndex(input string) [][2]int {
	matches := r.matcher.FindAll(input)
	result := make([][2]int, len(matches))
	for i, m := range matches {
		result[i] = [2]int{m.Start, m.End}
	}
	return result
}

// Replace replaces all matches with the replacement string
func (r *Regex) Replace(input, replacement string) string {
	matches := r.matcher.FindAll(input)
	if len(matches) == 0 {
		return input
	}

	runes := []rune(input)
	result := make([]rune, 0, len(runes))
	lastEnd := 0

	for _, m := range matches {
		result = append(result, runes[lastEnd:m.Start]...)
		result = append(result, []rune(replacement)...)
		lastEnd = m.End
	}
	result = append(result, runes[lastEnd:]...)

	return string(result)
}

// ReplaceFirst replaces only the first match
func (r *Regex) ReplaceFirst(input, replacement string) string {
	start, end, found := r.matcher.Find(input)
	if !found {
		return input
	}

	runes := []rune(input)
	result := make([]rune, 0, len(runes))
	result = append(result, runes[:start]...)
	result = append(result, []rune(replacement)...)
	result = append(result, runes[end:]...)

	return string(result)
}

// Split splits the input by the pattern
func (r *Regex) Split(input string) []string {
	matches := r.matcher.FindAll(input)
	if len(matches) == 0 {
		return []string{input}
	}

	runes := []rune(input)
	var result []string
	lastEnd := 0

	for _, m := range matches {
		result = append(result, string(runes[lastEnd:m.Start]))
		lastEnd = m.End
	}
	result = append(result, string(runes[lastEnd:]))

	return result
}

// Pattern returns the original pattern
func (r *Regex) Pattern() string {
	return r.pattern
}

// String returns the pattern (implements Stringer)
func (r *Regex) String() string {
	return r.pattern
}
