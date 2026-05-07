package main

import (
	"fmt"
)

func main() {
	var name string
	var age int8
	fmt.Println("Enter your name:")
	fmt.Scan(&name)
	fmt.Println("Hello, " + name + "!")
	fmt.Println("Enter your age:")
	fmt.Scan(&age)
	switch {
	case age >= 18:
		fmt.Println("You are an adult.")
		fallthrough
	case age < 18:
		fmt.Println("You are a minor.")
	default:
		fmt.Println("You are a senior.")
	}
}
