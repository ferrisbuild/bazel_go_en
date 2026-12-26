package greetings

import "example.com/course/greetings/internal/format"

func For(name, lang string) string {
	return format.Phrase(template(lang), name)
}

func Farewell(name string) string {
	return format.Phrase("See you later", name)
}
