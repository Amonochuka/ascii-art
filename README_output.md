**Output Function**

**Purpose**:

Prints words as ASCII art using a map of characters.

How it works, step by step:

-Takes a list of words (input) and a map of letters to 8-line ASCII art (charmap).

-For each word in the list:

~If the word is empty, just prints a blank line. Otherwise, for each of the 8 lines:

Build a line by putting together the corresponding line of each letter in the word.

Add that line to the result.

Prints all the lines, so the word appears in ASCII art.