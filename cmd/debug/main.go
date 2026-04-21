package main

import (
	"fmt"
	"regexengine"
)

func main() {
	// Simple test
	pattern := "a|b"
	input := "a"

	fmt.Printf("Pattern: %q\n", pattern)
	fmt.Printf("Input: %q\n", input)

	re, err := regexengine.Compile(pattern)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	result := re.Match(input)
	fmt.Printf("Match result: %v\n", result)

	// Also test partial
	fmt.Printf("MatchPartial result: %v\n", re.MatchPartial(input))
}
