package main

import "strings"

func CleanInput(s string) []string {
	str := strings.ToLower(strings.Trim(s, " "))
	res := strings.Fields(str)
	return res
}
