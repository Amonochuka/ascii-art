package main

import (
	"ascii-art/ascii"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Read arguments
	input := os.Args[1]
	//fmt.Println(input)
	if input == "" || input == "\\n" {
		if input == "\\n" {
			fmt.Println("")
		} else {
			os.Exit(0)
		}
		os.Exit(0)
	}

	inputLines := strings.Split(input, "\\n")

	lines, err := ascii.ReadLinesFromFile("standard.txt")
	if err != nil {
		return
	}

	// Read file and map the characters.
	charmap := ascii.MapToASCII(lines)

	// output our character
	ascii.OutputCharacters(inputLines, charmap)

}
