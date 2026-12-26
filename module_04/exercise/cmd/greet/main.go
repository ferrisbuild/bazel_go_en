package main

import (
	"fmt"
	"os"

	"example.com/course/greetings"
	"rsc.io/quote"
)

func main() {
	name, lang := "world", "en"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	if len(os.Args) > 2 {
		lang = os.Args[2]
	}
	fmt.Println(greetings.For(name, lang))
	fmt.Println(quote.Go())
}
