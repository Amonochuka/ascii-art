package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"ascii-art/ascii"
)

func main() {
	// Read arguments
	input := os.Args[1]
	//fmt.Println(input)
	if input == "" || input == "\\n"{
		if input == "\\n"{
			fmt.Println("")
		}else{
			os.Exit(0)
		}
		os.Exit(0)
	}
	file, err := os.Open("standard.txt")
	input2 := strings.Split(input, "\\n")
	fmt.Println(len(input2))
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// Read file and map the characters.
	charmap := ascii.MapToASCII(lines)

	// output our character
	ascii.OutputCharacters(input2, charmap)

}
