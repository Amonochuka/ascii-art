package main

import "os"
import "bufio"
import "log"

func main(){
	//Read arguments
	input := os.Args[1]
	file, err := os.Open("standard.txt")
	if err != nil{
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string

	for scanner.Scan(){
		lines = append(lines, scanner.Text())
	}
	
	// Read file and map the characters.
	// start := 1
	// charmap := make(map[rune][]string)
	// for char := ' '; char <= '~'; char++ {
	// 	charmap[char] = lines[start: start+8]
	// 	start += 9
	// }

// output our character
	// var res []string
	// for i := 0 ; i < 8; i ++{
	// 	var line string 
	// 	for _, letter := range input{
	// 		line += charmap[letter][i]
	// 	}
	// 	res = append(res, line)
	// }
	// for _, linec := range res{
	// 	println(linec, "$")
	// } 

}