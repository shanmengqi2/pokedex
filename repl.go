package main

import (
	"strings"
)

func cleanInput(text string) []string {
	strSlice := strings.Fields(strings.ToLower(text))
	return strSlice
}
