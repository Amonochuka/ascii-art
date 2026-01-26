package ascii

import "fmt"

func OutputCharacters(input []string, charmap map[rune][]string) {
	var res []string
	for _ , word := range input{
		if word == ""{
			res = append(res, word)
			continue
		}
		for i := 0; i < 8; i++ {
			var line string
			for _, letter := range word {
				line += charmap[letter][i]
			}
			res = append(res, line)
		}
	}  
	for _, linec := range res {
		fmt.Println(linec)
	}
}
