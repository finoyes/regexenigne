package regexengine

// TokenType represents the type of a regex token
type TokenType int

const (
	TokenLiteral   TokenType = iota // Regular character
	TokenDot                        // . (any character)
	TokenStar                       // * (zero or more)
	TokenPlus                       // + (one or more)
	TokenQuestion                   // ? (zero or one)
	TokenPipe                       // | (alternation)
	TokenLParen                     // ( (left parenthesis)
	TokenRParen                     // ) (right parenthesis)
	TokenLBracket                   // [ (left bracket for character class)
	TokenRBracket                   // ] (right bracket)
	TokenCaret                      // ^ (start anchor or negation in class)
	TokenDollar                     // $ (end anchor)
	TokenBackslash                  // \ (escape character)
	TokenDash                       // - (range in character class)
	TokenEOF                        // End of pattern
)

// Token represents a single regex token
type Token struct {
	Type  TokenType
	Value rune
}

// Lexer tokenizes a regex pattern
type Lexer struct {
	pattern []rune
	pos     int
}

// NewLexer creates a new lexer for the given pattern
func NewLexer(pattern string) *Lexer {
	return &Lexer{
		pattern: []rune(pattern),
		pos:     0,
	}
}

// Peek returns the current character without advancing
func (l *Lexer) Peek() rune {
	if l.pos >= len(l.pattern) {
		return 0
	}
	return l.pattern[l.pos]
}

// Advance moves to the next character and returns the current one
func (l *Lexer) Advance() rune {
	if l.pos >= len(l.pattern) {
		return 0
	}
	ch := l.pattern[l.pos]
	l.pos++
	return ch
}

// HasMore returns true if there are more characters to process
func (l *Lexer) HasMore() bool {
	return l.pos < len(l.pattern)
}

// NextToken returns the next token from the pattern
func (l *Lexer) NextToken() Token {
	if !l.HasMore() {
		return Token{Type: TokenEOF, Value: 0}
	}

	ch := l.Advance()

	switch ch {
	case '.':
		return Token{Type: TokenDot, Value: ch}
	case '*':
		return Token{Type: TokenStar, Value: ch}
	case '+':
		return Token{Type: TokenPlus, Value: ch}
	case '?':
		return Token{Type: TokenQuestion, Value: ch}
	case '|':
		return Token{Type: TokenPipe, Value: ch}
	case '(':
		return Token{Type: TokenLParen, Value: ch}
	case ')':
		return Token{Type: TokenRParen, Value: ch}
	case '[':
		return Token{Type: TokenLBracket, Value: ch}
	case ']':
		return Token{Type: TokenRBracket, Value: ch}
	case '^':
		return Token{Type: TokenCaret, Value: ch}
	case '$':
		return Token{Type: TokenDollar, Value: ch}
	case '-':
		return Token{Type: TokenDash, Value: ch}
	case '\\':
		// Handle escape sequences
		if l.HasMore() {
			escaped := l.Advance()
			return Token{Type: TokenLiteral, Value: l.handleEscape(escaped)}
		}
		return Token{Type: TokenLiteral, Value: ch}
	default:
		return Token{Type: TokenLiteral, Value: ch}
	}
}

// handleEscape processes escape sequences
func (l *Lexer) handleEscape(ch rune) rune {
	switch ch {
	case 'n':
		return '\n'
	case 't':
		return '\t'
	case 'r':
		return '\r'
	case '\\':
		return '\\'
	case '.', '*', '+', '?', '|', '(', ')', '[', ']', '^', '$', '-':
		return ch
	default:
		return ch
	}
}

// Tokenize returns all tokens from the pattern
func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	for {
		token := l.NextToken()
		tokens = append(tokens, token)
		if token.Type == TokenEOF {
			break
		}
	}
	return tokens
}
