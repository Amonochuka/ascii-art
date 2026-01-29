package main

import (
	"ascii-art/ascii"
	"fmt"
	"os"
	"strings"
)

func main() {
	//Error handling for invalid number of arguments
	if len(os.Args) != 2{
		fmt.Println("Invalid number of arguments")
		os.Exit(0)
	}
	// Read arguments
	input := os.Args[1]
	//fmt.Println(input)
	if input == "" || input == "\\n" || len(os.Args) != 2{
		if input == "\\n" {
			fmt.Println("")
		} else {
			os.Exit(0)
		}
	}

	inputLines := strings.Split(input, "\\n")
//Read the lines from the file
	lines, err := ascii.ReadLinesFromFile("standard.txt")
	if err != nil {
		return
	}

	// Read file and map the characters.
	charmap := ascii.MapToASCII(lines)

	// output our character
	ascii.OutputCharacters(inputLines, charmap)

}
