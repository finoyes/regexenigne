package regexengine

// NodeType represents the type of an AST node
type NodeType int

const (
	NodeLiteral     NodeType = iota // Single character
	NodeDot                         // Any character
	NodeConcat                      // Concatenation
	NodeAlternate                   // Alternation (|)
	NodeStar                        // Zero or more (*)
	NodePlus                        // One or more (+)
	NodeQuestion                    // Zero or one (?)
	NodeGroup                       // Grouped expression ()
	NodeCharClass                   // Character class []
	NodeAnchorStart                 // ^ start anchor
	NodeAnchorEnd                   // $ end anchor
)

// CharRange represents a character range in a character class
type CharRange struct {
	Start rune
	End   rune
}

// Node represents a node in the regex AST
type Node struct {
	Type    NodeType
	Value   rune        // For literal nodes
	Left    *Node       // For binary nodes (concat, alternate)
	Right   *Node       // For binary nodes
	Child   *Node       // For unary nodes (star, plus, question, group)
	Ranges  []CharRange // For character class
	Negated bool        // For negated character class [^...]
}

// Parser parses regex tokens into an AST
type Parser struct {
	tokens []Token
	pos    int
}

// NewParser creates a new parser
func NewParser(tokens []Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

// current returns the current token
func (p *Parser) current() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: TokenEOF}
	}
	return p.tokens[p.pos]
}

// advance moves to the next token
func (p *Parser) advance() Token {
	token := p.current()
	p.pos++
	return token
}

// peek returns the current token without advancing
func (p *Parser) peek() Token {
	return p.current()
}

// Parse parses the tokens and returns the AST root
func (p *Parser) Parse() (*Node, error) {
	return p.parseAlternation()
}

// parseAlternation parses alternation (lowest precedence)
func (p *Parser) parseAlternation() (*Node, error) {
	left, err := p.parseConcatenation()
	if err != nil {
		return nil, err
	}

	for p.peek().Type == TokenPipe {
		p.advance() // consume '|'
		right, err := p.parseConcatenation()
		if err != nil {
			return nil, err
		}
		left = &Node{
			Type:  NodeAlternate,
			Left:  left,
			Right: right,
		}
	}

	return left, nil
}

// parseConcatenation parses concatenation
func (p *Parser) parseConcatenation() (*Node, error) {
	var nodes []*Node

	for {
		token := p.peek()
		if token.Type == TokenEOF || token.Type == TokenPipe || token.Type == TokenRParen {
			break
		}

		node, err := p.parseQuantified()
		if err != nil {
			return nil, err
		}
		if node != nil {
			nodes = append(nodes, node)
		}
	}

	if len(nodes) == 0 {
		return nil, nil // Empty pattern
	}

	// Build left-associative concatenation tree
	result := nodes[0]
	for i := 1; i < len(nodes); i++ {
		result = &Node{
			Type:  NodeConcat,
			Left:  result,
			Right: nodes[i],
		}
	}

	return result, nil
}

// parseQuantified parses quantifiers (*, +, ?)
func (p *Parser) parseQuantified() (*Node, error) {
	node, err := p.parseAtom()
	if err != nil {
		return nil, err
	}

	switch p.peek().Type {
	case TokenStar:
		p.advance()
		return &Node{Type: NodeStar, Child: node}, nil
	case TokenPlus:
		p.advance()
		return &Node{Type: NodePlus, Child: node}, nil
	case TokenQuestion:
		p.advance()
		return &Node{Type: NodeQuestion, Child: node}, nil
	}

	return node, nil
}

// parseAtom parses atomic expressions
func (p *Parser) parseAtom() (*Node, error) {
	token := p.peek()

	switch token.Type {
	case TokenLiteral:
		p.advance()
		return &Node{Type: NodeLiteral, Value: token.Value}, nil

	case TokenDot:
		p.advance()
		return &Node{Type: NodeDot}, nil

	case TokenCaret:
		p.advance()
		return &Node{Type: NodeAnchorStart}, nil

	case TokenDollar:
		p.advance()
		return &Node{Type: NodeAnchorEnd}, nil

	case TokenLParen:
		p.advance() // consume '('
		node, err := p.parseAlternation()
		if err != nil {
			return nil, err
		}
		if p.peek().Type != TokenRParen {
			return nil, &ParseError{Message: "expected closing parenthesis"}
		}
		p.advance() // consume ')'
		return &Node{Type: NodeGroup, Child: node}, nil

	case TokenLBracket:
		return p.parseCharClass()

	case TokenDash:
		// Dash outside character class is a literal
		p.advance()
		return &Node{Type: NodeLiteral, Value: '-'}, nil

	default:
		return nil, nil
	}
}

// parseCharClass parses a character class [...]
func (p *Parser) parseCharClass() (*Node, error) {
	p.advance() // consume '['

	negated := false
	if p.peek().Type == TokenCaret {
		negated = true
		p.advance()
	}

	var ranges []CharRange

	for p.peek().Type != TokenRBracket && p.peek().Type != TokenEOF {
		start := p.advance()
		startChar := start.Value

		// Check for range
		if p.peek().Type == TokenDash {
			p.advance() // consume '-'
			if p.peek().Type == TokenRBracket {
				// Trailing dash is literal
				ranges = append(ranges, CharRange{Start: startChar, End: startChar})
				ranges = append(ranges, CharRange{Start: '-', End: '-'})
				continue
			}
			end := p.advance()
			endChar := end.Value
			ranges = append(ranges, CharRange{Start: startChar, End: endChar})
		} else {
			ranges = append(ranges, CharRange{Start: startChar, End: startChar})
		}
	}

	if p.peek().Type != TokenRBracket {
		return nil, &ParseError{Message: "expected closing bracket"}
	}
	p.advance() // consume ']'

	return &Node{
		Type:    NodeCharClass,
		Ranges:  ranges,
		Negated: negated,
	}, nil
}

// ParseError represents a parsing error
type ParseError struct {
	Message string
}

func (e *ParseError) Error() string {
	return e.Message
}
