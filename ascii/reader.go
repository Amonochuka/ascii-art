package ascii

import (
	"bufio"
	"bytes"

	"fmt"
)

// ReadLinesFromFile reads a banner file from the embedded FS using a bufio.Scanner
func ReadLinesFromFile(filename string) ([]string, error) {
	// Read file from embed FS
	data, err := bannerFS.ReadFile("banners/" + filename)
	if err != nil {
		return nil, fmt.Errorf("could not read banner file '%s': %w", filename, err)
	}

	// Use bufio.Scanner to split into lines
	scanner := bufio.NewScanner(bytes.NewReader(data))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}
