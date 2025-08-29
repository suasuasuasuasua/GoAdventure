// https://gobyexample.com/strings-and-runes
package main

import "fmt"
import "unicode/utf8"

func main() {
	// a string in go is secretely a slice of bytes. these are defined as
	// containers of text which are encoded in utf8
	//
	// while other languages treats strings as a sequence of characters, go
	// treats strings as a seqeuence of runes
	//
	// runes are integers that represent a unicode code point, which allows
	// you to represent more possible characters than 255 in a byte

	// strings are actually byte arrays []byte
	const s = "สวัสดี"

	fmt.Println("Len:", len(s))
	// this loop prints all the hex values of all the bytes
	for i := 0; i < len(s); i++ {
		fmt.Printf("%x ", s[i])
	}
	fmt.Println()

	// there is a distinction between the length of the string and the
	// number of runes in the string. while simple strings like "abc" may
	// have an equal count for both, a string (like the one above) may takes
	// many more bytes to represent
	fmt.Println("Rune count:", utf8.RuneCountInString(s))

	for idx, runeValue := range s {
		fmt.Printf("%#U starts at %d\n", runeValue, idx)
	}
	fmt.Println("\nUsing DecodeRuneInString")
	for i, w := 0, 0; i < len(s); i += w {
		// manually decode each rune and move using the width value
		// through the length of the string (bytes)
		runeValue, width := utf8.DecodeRuneInString(s[i:])
		fmt.Printf("%#U starts at %d\n", runeValue, i)
		w = width

		examineRune(runeValue)
	}
}

func examineRune(r rune) {
	// single quote for rune literals, not double
	if r == 't' {
		fmt.Println("found tee")
	} else if r == 'ส' {
		fmt.Println("found so sua")
	}

}
