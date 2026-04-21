package regexengine

// Matcher executes the NFA against input strings
type Matcher struct {
	nfa *NFA
}

// NewMatcher creates a new matcher for the given NFA
func NewMatcher(nfa *NFA) *Matcher {
	return &Matcher{nfa: nfa}
}

// stateList tracks visited states to avoid infinite loops
type stateList struct {
	states  []*State
	visited map[*State]bool
}

func newStateList() *stateList {
	return &stateList{
		states:  make([]*State, 0),
		visited: make(map[*State]bool),
	}
}

func (sl *stateList) add(s *State) {
	if s == nil || sl.visited[s] {
		return
	}
	sl.visited[s] = true
	sl.states = append(sl.states, s)
}

func (sl *stateList) clear() {
	sl.states = sl.states[:0]
	for k := range sl.visited {
		delete(sl.visited, k)
	}
}

// addState adds a state and follows epsilon transitions
func (m *Matcher) addState(list *stateList, state *State, input []rune, pos int) {
	if state == nil || list.visited[state] {
		return
	}

	// Handle split states (epsilon transitions)
	if state.Type == StateSplit {
		m.addState(list, state.Out1, input, pos)
		m.addState(list, state.Out2, input, pos)
		return
	}

	// Handle anchors
	if state.IsStart {
		if pos == 0 {
			m.addState(list, state.Out1, input, pos)
		}
		return
	}

	if state.IsEnd {
		if pos == len(input) {
			m.addState(list, state.Out1, input, pos)
		}
		return
	}

	list.add(state)
}

// Match checks if the entire input matches the pattern
func (m *Matcher) Match(input string) bool {
	runes := []rune(input)
	return m.matchAt(runes, 0, true)
}

// MatchPartial checks if any part of the input matches the pattern
func (m *Matcher) MatchPartial(input string) bool {
	runes := []rune(input)

	// Try matching at each position
	for i := 0; i <= len(runes); i++ {
		if m.matchAt(runes, i, false) {
			return true
		}
	}
	return false
}

// Find returns the first match in the input
func (m *Matcher) Find(input string) (start, end int, found bool) {
	runes := []rune(input)

	for i := 0; i <= len(runes); i++ {
		if endPos, ok := m.findMatchEnd(runes, i); ok {
			return i, endPos, true
		}
	}
	return 0, 0, false
}

// FindAll returns all non-overlapping matches
func (m *Matcher) FindAll(input string) []Match {
	runes := []rune(input)
	var matches []Match

	i := 0
	for i <= len(runes) {
		if endPos, ok := m.findMatchEnd(runes, i); ok && endPos > i {
			matches = append(matches, Match{
				Start: i,
				End:   endPos,
				Text:  string(runes[i:endPos]),
			})
			i = endPos
		} else {
			i++
		}
	}
	return matches
}

// Match represents a matched substring
type Match struct {
	Start int
	End   int
	Text  string
}

// matchAt checks if the pattern matches starting at position pos
func (m *Matcher) matchAt(input []rune, startPos int, fullMatch bool) bool {
	current := newStateList()
	next := newStateList()

	// Initialize with start state
	m.addState(current, m.nfa.Start, input, startPos)

	pos := startPos
	for pos <= len(input) {
		// Check if we've reached an accept state
		for _, state := range current.states {
			if state.Type == StateMatch || state == m.nfa.End {
				if !fullMatch || pos == len(input) {
					return true
				}
			}
		}

		if pos == len(input) {
			break
		}

		ch := input[pos]

		// Process each current state
		for _, state := range current.states {
			if state.matches(ch) {
				m.addState(next, state.Out1, input, pos+1)
			}
		}

		// Swap current and next
		current, next = next, current
		next.clear()
		pos++
	}

	// Final check for accept states
	for _, state := range current.states {
		if state.Type == StateMatch || state == m.nfa.End {
			return true
		}
	}

	return false
}

// findMatchEnd finds the end position of a match starting at startPos
func (m *Matcher) findMatchEnd(input []rune, startPos int) (int, bool) {
	current := newStateList()
	next := newStateList()

	m.addState(current, m.nfa.Start, input, startPos)

	lastMatch := -1
	pos := startPos

	for pos <= len(input) {
		// Check if we've reached an accept state
		for _, state := range current.states {
			if state.Type == StateMatch || state == m.nfa.End {
				lastMatch = pos
			}
		}

		if pos == len(input) {
			break
		}

		ch := input[pos]

		// Process each current state
		for _, state := range current.states {
			if state.matches(ch) {
				m.addState(next, state.Out1, input, pos+1)
			}
		}

		if len(next.states) == 0 {
			break
		}

		current, next = next, current
		next.clear()
		pos++
	}

	// Final check for accept states
	for _, state := range current.states {
		if state.Type == StateMatch || state == m.nfa.End {
			lastMatch = pos
		}
	}

	if lastMatch >= startPos {
		return lastMatch, true
	}
	return 0, false
}
