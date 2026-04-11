package main

import (
	"fmt"
	"os"
)

func main() {
	var name string
	var age int8
	fmt.Println("Enter your name:")
	fmt.Scan(&name)
	fmt.Println("Hello, " + name + "!")
	fmt.Println("Enter your age:")
	fmt.Scan(&age)
	fmt.Printf("You are %d years old.\n", age)
	if age < 18 {
		fmt.Println("You are a minor.")
		os.Exit(0)
	}
}
