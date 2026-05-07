package main

import "fmt"

func main() {
	var name string
	var location string
	var age int8
	fmt.Println("enter you location:")
	fmt.Scan(&location)
	fmt.Println("enter your name:")
	fmt.Scan(&name)
	fmt.Println("hello", name, "from", location)
	fmt.Println("enter your age:")
	fmt.Scan(&age)
	switch {
	case age >= 18:
		fmt.Println("привет", name, "ты взрослый")
	case age < 18:
		fmt.Println("привет", name, "ты еще ребенок")
	}
	for i := 0; i < 5; i++ {
		fmt.Println("цикл номер", i)
	}
}
