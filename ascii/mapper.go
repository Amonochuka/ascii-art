package ascii

func MapToASCII(lines []string) map[rune][]string {
	charmap := make(map[rune][]string)
	start := 1 // skip first line if empty in banner file

	for char := ' '; char <= '~'; char++ {
		// make a copy of the slice so underlying array isn't shared
		charmap[char] = append([]string(nil), lines[start:start+8]...)
		start += 9
	}

	return charmap
}
