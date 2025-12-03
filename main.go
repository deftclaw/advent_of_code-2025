package main

import (
	"fmt"
	. "d01"
)

func main() {
	lines, err := readLines("d01/input")
	if check(err) { return }

	fmt.Println("Puzzle1 returned:", Puzzle1(lines))
}
