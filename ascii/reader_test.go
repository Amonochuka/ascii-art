package ascii

import "testing"
import "fmt"

func TestReader(t *testing.T){
	lines , _ := ReadLinesFromFile("../standard.txt")
	got := len(lines)
	fmt.Println(len(lines))

	want := 855

	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}