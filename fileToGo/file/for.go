package main

import (
	"fmt"
)

func main() {
	var items []int = []int{1, 2, 3, 4, 5}
	for i, l := range items {
		fmt.Println(recover(), i+1, l)
	}
}
