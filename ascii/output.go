package ascii

import "fmt"

func BuildASCII(input []string, charmap map[rune][]string) []string {
	var res []string

	for _, word := range input {
		if word == "" {
			res = append(res, "")
			continue
		}
		// build the 8 lines for this word
		for i := 0; i < 8; i++ {
			line := ""
			for _, letter := range word {
				// if the letter is missing in banner, use blank
				if chars, ok := charmap[letter]; ok {
					line += chars[i]
				} else {
					line += "        " // 8 spaces as fallback
				}
			}
			res = append(res, line)
		}
	}
	return res
}

func OutputCharacters(input []string, charmap map[rune][]string) {
	for _, line := range BuildASCII(input, charmap) {
		fmt.Println(line)
	}
}
