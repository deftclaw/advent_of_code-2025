package main

import (
	"fmt"
	"os"
	"strings"
)

func check(err error) bool {
	if err == nil { return false }

	fmt.Printf("Error: %s\n", err)
	return true
}

func readLines(file string) (result []string, err error) {
	content, err := os.ReadFile(file)
	if check(err) { return []string{}, err }

	result = strings.Split(string(content), "\n")

	return
}

func delimComma(line string) []string {
	return strings.Split(line, ",");
}
