package main

import (
	"fmt"
	"os"

	"example.com/course/greetings"
)

func main() {
	name := "world"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greetings.Farewell(name))
}
