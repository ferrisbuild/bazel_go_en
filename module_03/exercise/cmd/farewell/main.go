package main

import (
	"fmt"
	"os"

	"example.com/course/greetings"
	"example.com/course/greetings/daytime"
)

func main() {
	name := "world"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greetings.Farewell(name))
	fmt.Println(daytime.Greeting(21) + ".")
}
