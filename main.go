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
	if input == "" || input == "\\n" || len(input) != 1 {
		if input == "\\n" {
			fmt.Println("")
		} else if len(input) != 1 {
			fmt.Println("Invalid number of arguments")
			os.Exit(0)
		}
		os.Exit(0)
	}

	//Split the input based on the "\n" delimeter
	inputLines := strings.Split(input, "\\n")

	// Readlines from the file
	lines, err := ascii.ReadLinesFromFile("standard.txt")
	if err != nil {
		return
	}

	// Read file and map the characters.
	charmap := ascii.MapToASCII(lines)

	// output our character
	ascii.OutputCharacters(inputLines, charmap)

}
