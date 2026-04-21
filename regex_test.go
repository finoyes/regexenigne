package regexengine

import (
	"testing"
)

func TestLiteralMatch(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"hello", "hello", true},
		{"hello", "world", false},
		{"abc", "abc", true},
		{"abc", "abcd", false},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestDotMatch(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"a.c", "abc", true},
		{"a.c", "adc", true},
		{"a.c", "ac", false},
		{"...", "abc", true},
		{"...", "ab", false},
		{".", "x", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestStarQuantifier(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"a*", "", true},
		{"a*", "a", true},
		{"a*", "aaa", true},
		{"a*", "b", false},
		{"ab*c", "ac", true},
		{"ab*c", "abc", true},
		{"ab*c", "abbbbc", true},
		{".*", "anything", true},
		{"a.*b", "ab", true},
		{"a.*b", "axxxb", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestPlusQuantifier(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"a+", "a", true},
		{"a+", "aaa", true},
		{"a+", "", false},
		{"ab+c", "abc", true},
		{"ab+c", "abbbc", true},
		{"ab+c", "ac", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestQuestionQuantifier(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"a?", "", true},
		{"a?", "a", true},
		{"a?", "aa", false},
		{"ab?c", "ac", true},
		{"ab?c", "abc", true},
		{"ab?c", "abbc", false},
		{"colou?r", "color", true},
		{"colou?r", "colour", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAlternation(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"a|b", "a", true},
		{"a|b", "b", true},
		{"a|b", "c", false},
		{"cat|dog", "cat", true},
		{"cat|dog", "dog", true},
		{"cat|dog", "bird", false},
		{"a|b|c", "a", true},
		{"a|b|c", "b", true},
		{"a|b|c", "c", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestGrouping(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"(ab)+", "ab", true},
		{"(ab)+", "abab", true},
		{"(ab)+", "a", false},
		{"(a|b)+", "aaa", true},
		{"(a|b)+", "bbb", true},
		{"(a|b)+", "ababab", true},
		{"a(bc)*d", "ad", true},
		{"a(bc)*d", "abcd", true},
		{"a(bc)*d", "abcbcd", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestCharacterClass(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"[abc]", "a", true},
		{"[abc]", "b", true},
		{"[abc]", "d", false},
		{"[a-z]", "m", true},
		{"[a-z]", "A", false},
		{"[0-9]+", "123", true},
		{"[a-zA-Z]+", "Hello", true},
		{"[^abc]", "d", true},
		{"[^abc]", "a", false},
		{"[^0-9]", "x", true},
		{"[^0-9]", "5", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAnchors(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		partial bool
		want    bool
	}{
		{"^hello", "hello world", true, true},
		{"^hello", "say hello", true, false},
		{"world$", "hello world", true, true},
		{"world$", "world hello", true, false},
		{"^hello$", "hello", false, true},
		{"^hello$", "hello world", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			var got bool
			if tt.partial {
				got = re.MatchPartial(tt.input)
			} else {
				got = re.Match(tt.input)
			}
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestEscapeSequences(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{`\.`, ".", true},
		{`\.`, "a", false},
		{`\*`, "*", true},
		{`\+`, "+", true},
		{`\?`, "?", true},
		{`\(`, "(", true},
		{`\)`, ")", true},
		{`\[`, "[", true},
		{`\]`, "]", true},
		{`\\`, `\`, true},
		{`\|`, "|", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    string
		found   bool
	}{
		{"[0-9]+", "abc123def", "123", true},
		{"hello", "say hello world", "hello", true},
		{"xyz", "abc", "", false},
		{"a+", "baaaac", "aaaa", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got, found := re.Find(tt.input)
			if found != tt.found {
				t.Errorf("Find(%q) found = %v, want %v", tt.input, found, tt.found)
			}
			if got != tt.want {
				t.Errorf("Find(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFindAll(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    []string
	}{
		{"[0-9]+", "a1b2c3", []string{"1", "2", "3"}},
		{"[a-z]+", "ABC", nil},
		{"ab", "ababab", []string{"ab", "ab", "ab"}},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.FindAll(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("FindAll(%q) = %v, want %v", tt.input, got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("FindAll(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestReplace(t *testing.T) {
	tests := []struct {
		pattern     string
		input       string
		replacement string
		want        string
	}{
		{"[0-9]+", "a1b2c3", "X", "aXbXcX"},
		{"hello", "hello world", "hi", "hi world"},
		{"cat", "no match", "dog", "no match"},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Replace(tt.input, tt.replacement)
			if got != tt.want {
				t.Errorf("Replace(%q, %q) = %q, want %q", tt.input, tt.replacement, got, tt.want)
			}
		})
	}
}

func TestSplit(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    []string
	}{
		{",", "a,b,c", []string{"a", "b", "c"}},
		{"[,;]", "a,b;c", []string{"a", "b", "c"}},
		{"-+", "a--b---c", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Split(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("Split(%q) = %v, want %v", tt.input, got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Split(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestComplexPatterns(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		// Email-like pattern (simplified)
		{"[a-zA-Z0-9]+@[a-zA-Z0-9]+\\.[a-zA-Z]+", "test@example.com", true},
		// Phone number pattern
		{"[0-9][0-9][0-9]-[0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]", "123-456-7890", true},
		// URL-like pattern (simplified)
		{"https?://[a-zA-Z0-9.]+", "https://example.com", true},
		{"https?://[a-zA-Z0-9.]+", "http://test.org", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.Match(tt.input)
			if got != tt.want {
				t.Errorf("Match(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestMatchPartial(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"hello", "say hello world", true},
		{"[0-9]+", "abc123def", true},
		{"xyz", "abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.input, func(t *testing.T) {
			re := MustCompile(tt.pattern)
			got := re.MatchPartial(tt.input)
			if got != tt.want {
				t.Errorf("MatchPartial(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
