# Regex Engine (Go)

A pure Go regular expression engine implementation. Supports compiling, matching, finding, replacing, and splitting strings using regex patterns. Includes CLI, GUI, and Windows app demos.

## Features
- Regex pattern compilation
- Full and partial string matching
- Find first/all matches and their indices
- Replace (all/first) matches
- Split strings by pattern
- Character classes, quantifiers, alternation, grouping, anchors
- Demo CLI, GUI (web), and Windows desktop app

## How It Works
1. **Lexing**: The pattern is tokenized (see `lexer.go`).
2. **Parsing**: Tokens are parsed into an AST (see `parser.go`).
3. **NFA Compilation**: AST is compiled to a non-deterministic finite automaton (NFA) (`nfa.go`).
4. **Matching**: The NFA is executed against input strings (`matcher.go`).
5. **API**: The main API is in `regex.go`:
   - `Compile(pattern)` / `MustCompile(pattern)`
   - `Match(input)`, `MatchPartial(input)`
   - `Find(input)`, `FindAll(input)`, `FindIndex(input)`, `FindAllIndex(input)`
   - `Replace(input, replacement)`, `ReplaceFirst(input, replacement)`
   - `Split(input)`

## Usage

### 1. CLI Demo
Run the demo in terminal:
```sh
go run ./cmd/demo/main.go
```

### 2. Debug Example
Run a simple debug example:
```sh
go run ./cmd/debug/main.go
```

### 3. Web GUI
Start the web server:
```sh
go run ./cmd/gui/main.go
```
Open [http://localhost:8080](http://localhost:8080) in your browser.

### 4. Windows Desktop App
Requires [gioui.org](https://gioui.org/) (see `go.mod`).
```sh
go run ./cmd/winapp/main.go
```

## Library Example
```go
import "regexengine"

re := regexengine.MustCompile("[a-z]+")
matched := re.Match("hello") // true
matches := re.FindAll("Order 123 has 45 items") // ["Order", "has", "items"]
replaced := re.Replace("Order 123", "X") // "Order X"
split := re.Split("apple,banana;cherry orange") // ["apple", "banana", "cherry", "orange"]
```

## Testing
Run all unit tests:
```sh
go test ./...
```

## Dependencies
- Go 1.24+
- [gioui.org](https://gioui.org/) (for Windows app)

## Project Structure
- `regex.go` — main API
- `lexer.go` — pattern tokenizer
- `parser.go` — AST builder
- `nfa.go` — NFA compiler
- `matcher.go` — NFA executor
- `cmd/demo/` — CLI demo
- `cmd/debug/` — debug CLI
- `cmd/gui/` — web GUI
- `cmd/winapp/` — Windows desktop app

## License
MIT
