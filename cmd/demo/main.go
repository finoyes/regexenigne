package main

import (
	"fmt"
	"regexengine"
)

func main() {
	fmt.Println("=== Regex Engine Demo ===")
	fmt.Println()

	// Basic matching
	fmt.Println("1. Basic Literal Matching:")
	re := regexengine.MustCompile("hello")
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'hello': %v\n", re.Match("hello"))
	fmt.Printf("   Match 'world': %v\n", re.Match("world"))
	fmt.Println()

	// Dot (any character)
	fmt.Println("2. Dot (Any Character):")
	re = regexengine.MustCompile("a.c")
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'abc': %v\n", re.Match("abc"))
	fmt.Printf("   Match 'adc': %v\n", re.Match("adc"))
	fmt.Printf("   Match 'ac': %v\n", re.Match("ac"))
	fmt.Println()

	// Quantifiers
	fmt.Println("3. Quantifiers (* + ?):")
	re = regexengine.MustCompile("ab*c")
	fmt.Printf("   Pattern: %q (b zero or more times)\n", re.Pattern())
	fmt.Printf("   Match 'ac': %v\n", re.Match("ac"))
	fmt.Printf("   Match 'abc': %v\n", re.Match("abc"))
	fmt.Printf("   Match 'abbbc': %v\n", re.Match("abbbc"))

	re = regexengine.MustCompile("ab+c")
	fmt.Printf("   Pattern: %q (b one or more times)\n", re.Pattern())
	fmt.Printf("   Match 'ac': %v\n", re.Match("ac"))
	fmt.Printf("   Match 'abc': %v\n", re.Match("abc"))

	re = regexengine.MustCompile("colou?r")
	fmt.Printf("   Pattern: %q (u zero or one time)\n", re.Pattern())
	fmt.Printf("   Match 'color': %v\n", re.Match("color"))
	fmt.Printf("   Match 'colour': %v\n", re.Match("colour"))
	fmt.Println()

	// Alternation
	fmt.Println("4. Alternation (|):")
	re = regexengine.MustCompile("cat|dog")
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'cat': %v\n", re.Match("cat"))
	fmt.Printf("   Match 'dog': %v\n", re.Match("dog"))
	fmt.Printf("   Match 'bird': %v\n", re.Match("bird"))
	fmt.Println()

	// Character Classes
	fmt.Println("5. Character Classes ([...]):")
	re = regexengine.MustCompile("[a-z]+")
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'hello': %v\n", re.Match("hello"))
	fmt.Printf("   Match 'HELLO': %v\n", re.Match("HELLO"))

	re = regexengine.MustCompile("[^0-9]+")
	fmt.Printf("   Pattern: %q (not digits)\n", re.Pattern())
	fmt.Printf("   Match 'abc': %v\n", re.Match("abc"))
	fmt.Printf("   Match '123': %v\n", re.Match("123"))
	fmt.Println()

	// Grouping
	fmt.Println("6. Grouping (()):")
	re = regexengine.MustCompile("(ab)+")
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'ab': %v\n", re.Match("ab"))
	fmt.Printf("   Match 'abab': %v\n", re.Match("abab"))
	fmt.Printf("   Match 'aba': %v\n", re.Match("aba"))
	fmt.Println()

	// Find operations
	fmt.Println("7. Find Operations:")
	re = regexengine.MustCompile("[0-9]+")
	text := "Order 123 has 45 items"
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Text: %q\n", text)

	match, found := re.Find(text)
	fmt.Printf("   Find: %q (found: %v)\n", match, found)

	allMatches := re.FindAll(text)
	fmt.Printf("   FindAll: %v\n", allMatches)
	fmt.Println()

	// Replace
	fmt.Println("8. Replace:")
	re = regexengine.MustCompile("[0-9]+")
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Replace in %q with 'X': %q\n", text, re.Replace(text, "X"))
	fmt.Println()

	// Split
	fmt.Println("9. Split:")
	re = regexengine.MustCompile("[,;\\s]+")
	csv := "apple,banana;cherry orange"
	fmt.Printf("   Pattern: %q\n", re.Pattern())
	fmt.Printf("   Split %q: %v\n", csv, re.Split(csv))
	fmt.Println()

	// Complex patterns
	fmt.Println("10. Complex Patterns:")

	// Email-like
	re = regexengine.MustCompile("[a-zA-Z0-9]+@[a-zA-Z0-9]+\\.[a-zA-Z]+")
	fmt.Printf("   Email pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'user@example.com': %v\n", re.Match("user@example.com"))

	// URL-like
	re = regexengine.MustCompile("https?://[a-zA-Z0-9.]+")
	fmt.Printf("   URL pattern: %q\n", re.Pattern())
	fmt.Printf("   Match 'https://google.com': %v\n", re.Match("https://google.com"))
	fmt.Printf("   Match 'http://test.org': %v\n", re.Match("http://test.org"))
	fmt.Println()

	fmt.Println("=== Demo Complete ===")
}
