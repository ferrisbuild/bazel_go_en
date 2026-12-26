package format

import "strings"

func Phrase(template, name string) string {
	return template + ", " + Capitalize(name) + "."
}

func Capitalize(word string) string {
	if word == "" {
		return word
	}
	return strings.ToUpper(word[:1]) + word[1:]
}
