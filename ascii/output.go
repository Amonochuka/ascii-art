package ascii

import "fmt"

func OutputCharacters(input string, charmap map[rune][]string) {
	var res []string
	for i := 0; i < 8; i++ {
		var line string
		for _, letter := range input {
			line += charmap[letter][i]
		}
		res = append(res, line)
	}
	for _, linec := range res {
		fmt.Println(linec, "$")
	}
}
