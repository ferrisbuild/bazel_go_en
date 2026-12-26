package main

import (
	"fmt"
	"os"
)

func userDir() string {
	if dir := os.Getenv("BUILD_WORKING_DIRECTORY"); dir != "" {
		return dir
	}
	dir, _ := os.Getwd()
	return dir
}

func main() {
	dir, _ := os.Getwd()
	fmt.Println("os.Getwd():", dir)
	fmt.Println("userDir():", userDir())
	if len(os.Args) > 1 && os.Args[1] == "panic" {
		panic("on purpose")
	}
}
