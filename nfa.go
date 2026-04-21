package regexengine

// StateType represents the type of NFA state
type StateType int

const (
	StateNormal StateType = iota
	StateMatch            // Accept state
	StateSplit            // Epsilon split (for alternation, quantifiers)
)

// State represents a state in the NFA
type State struct {
	Type     StateType
	Char     rune        // Character to match (for normal states)
	MatchAny bool        // Match any character (.)
	Ranges   []CharRange // Character class ranges
	Negated  bool        // Negated character class
	Out1     *State      // First transition
	Out2     *State      // Second transition (for splits)
	IsStart  bool        // Start anchor (^)
	IsEnd    bool        // End anchor ($)
}

// NFA represents a non-deterministic finite automaton fragment
type NFA struct {
	Start *State
	End   *State
}

// Compiler compiles an AST into an NFA
type Compiler struct{}

// NewCompiler creates a new compiler
func NewCompiler() *Compiler {
	return &Compiler{}
}

// Compile compiles an AST node into an NFA
func (c *Compiler) Compile(node *Node) *NFA {
	if node == nil {
		// Empty pattern matches everything
		start := &State{Type: StateMatch}
		return &NFA{Start: start, End: start}
	}

	switch node.Type {
	case NodeLiteral:
		return c.compileLiteral(node)
	case NodeDot:
		return c.compileDot()
	case NodeConcat:
		return c.compileConcat(node)
	case NodeAlternate:
		return c.compileAlternate(node)
	case NodeStar:
		return c.compileStar(node)
	case NodePlus:
		return c.compilePlus(node)
	case NodeQuestion:
		return c.compileQuestion(node)
	case NodeGroup:
		return c.Compile(node.Child)
	case NodeCharClass:
		return c.compileCharClass(node)
	case NodeAnchorStart:
		return c.compileAnchorStart()
	case NodeAnchorEnd:
		return c.compileAnchorEnd()
	default:
		start := &State{Type: StateMatch}
		return &NFA{Start: start, End: start}
	}
}

// compileLiteral compiles a literal character
func (c *Compiler) compileLiteral(node *Node) *NFA {
	end := &State{Type: StateNormal}
	start := &State{
		Type: StateNormal,
		Char: node.Value,
		Out1: end,
	}
	return &NFA{Start: start, End: end}
}

// compileDot compiles a dot (any character)
func (c *Compiler) compileDot() *NFA {
	end := &State{Type: StateNormal}
	start := &State{
		Type:     StateNormal,
		MatchAny: true,
		Out1:     end,
	}
	return &NFA{Start: start, End: end}
}

// compileConcat compiles a concatenation
func (c *Compiler) compileConcat(node *Node) *NFA {
	left := c.Compile(node.Left)
	right := c.Compile(node.Right)

	// Connect left end to right start
	*left.End = *right.Start
	return &NFA{Start: left.Start, End: right.End}
}

// compileAlternate compiles an alternation (|)
func (c *Compiler) compileAlternate(node *Node) *NFA {
	left := c.Compile(node.Left)
	right := c.Compile(node.Right)

	// Create split state pointing to both alternatives
	start := &State{
		Type: StateSplit,
		Out1: left.Start,
		Out2: right.Start,
	}

	// Create common end state
	end := &State{Type: StateNormal}

	// Convert end states to split states with epsilon transition to common end
	left.End.Type = StateSplit
	left.End.Out1 = end
	left.End.Out2 = nil

	right.End.Type = StateSplit
	right.End.Out1 = end
	right.End.Out2 = nil

	return &NFA{Start: start, End: end}
}

// compileStar compiles a star quantifier (zero or more)
func (c *Compiler) compileStar(node *Node) *NFA {
	child := c.Compile(node.Child)

	// Create split state: can either enter child or skip
	start := &State{
		Type: StateSplit,
	}
	end := &State{Type: StateNormal}

	start.Out1 = child.Start // Enter child
	start.Out2 = end         // Skip

	// Child loops back to start
	child.End.Type = StateSplit
	child.End.Out1 = child.Start // Loop back
	child.End.Out2 = end         // Exit

	return &NFA{Start: start, End: end}
}

// compilePlus compiles a plus quantifier (one or more)
func (c *Compiler) compilePlus(node *Node) *NFA {
	child := c.Compile(node.Child)

	// Must match at least once, then optionally loop
	end := &State{Type: StateNormal}

	child.End.Type = StateSplit
	child.End.Out1 = child.Start // Loop back
	child.End.Out2 = end         // Exit

	return &NFA{Start: child.Start, End: end}
}

// compileQuestion compiles a question quantifier (zero or one)
func (c *Compiler) compileQuestion(node *Node) *NFA {
	child := c.Compile(node.Child)

	// Create split state: can either enter child or skip
	start := &State{
		Type: StateSplit,
		Out1: child.Start, // Enter child
	}
	end := &State{Type: StateNormal}

	start.Out2 = end // Skip

	// Convert child end to split state with epsilon transition to end
	child.End.Type = StateSplit
	child.End.Out1 = end
	child.End.Out2 = nil

	return &NFA{Start: start, End: end}
}

// compileCharClass compiles a character class
func (c *Compiler) compileCharClass(node *Node) *NFA {
	end := &State{Type: StateNormal}
	start := &State{
		Type:    StateNormal,
		Ranges:  node.Ranges,
		Negated: node.Negated,
		Out1:    end,
	}
	return &NFA{Start: start, End: end}
}

// compileAnchorStart compiles a start anchor (^)
func (c *Compiler) compileAnchorStart() *NFA {
	end := &State{Type: StateNormal}
	start := &State{
		Type:    StateNormal,
		IsStart: true,
		Out1:    end,
	}
	return &NFA{Start: start, End: end}
}

// compileAnchorEnd compiles an end anchor ($)
func (c *Compiler) compileAnchorEnd() *NFA {
	end := &State{Type: StateNormal}
	start := &State{
		Type:  StateNormal,
		IsEnd: true,
		Out1:  end,
	}
	return &NFA{Start: start, End: end}
}

// matches checks if a state matches a character
func (s *State) matches(ch rune) bool {
	if s.MatchAny {
		return ch != '\n' // Dot doesn't match newline by default
	}

	if len(s.Ranges) > 0 {
		inRange := false
		for _, r := range s.Ranges {
			if ch >= r.Start && ch <= r.End {
				inRange = true
				break
			}
		}
		if s.Negated {
			return !inRange
		}
		return inRange
	}

	return s.Char == ch
}
