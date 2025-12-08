package main

import (
	"fmt"
	. "d01"
	. "d02"
)

func main() {
	err := fmt.Errorf("")
	input := make(map[string][]string)

	input["p1"], err = readLines("d01/input")
	if check(err) { return }
	input["p2"], err = readLines("d02/input")
	if check(err) { return }

	fmt.Println("Puzzle1 returned:", Puzzle1(input["p1"]))
	fmt.Println("Puzzle2 returned:", Puzzle2(input["p2"]))
}
