TestMapToASCII tests the MapToASCII function
The purpose of MapToASCII is to convert a flat list of ASCII "lines" into a map where each printable ASCII character (' ' to '~') maps to 8 lines of ASCII art.
	
	Step 1: 
	Calculate the number of printable ASCII characters
	 ' ' (space) has ASCII code 32
	 '~' (tilde) has ASCII code 126
	 totalChars = 126 - 32 + 1 = 95 printable characters
	 totalChars := int('~' - ' ' + 1)

	Step 2: 
	Calculate the total number of lines needed in our input slice
	 Each character in the ASCII art uses 9 lines,but MapToASCII only stores 8 lines per character in the map.
	 The first line (index 0) is skipped (usually header or padding), so we add 1.
	 totalLines := 1 + totalChars*9

	Step 3: 
	Create a slice to simulate the ASCII art input lines
	 Fill it with placeholder strings ("line") so we can test the mapping algorithm.
	

	Step 4: 
	Call the function we want to test
	 MapToASCII will take the flat 'lines' slice and convert it into a map,where each ASCII character maps to a slice of 8 lines.
	

	Step 5: 
	Verify that the number of characters in the resulting map is correct
	 There should be exactly totalChars entries (from ' ' to '~')

	Step 6: 
	Verify that each character in the map has exactly 8 lines
	 This ensures MapToASCII correctly slices 8 lines per character