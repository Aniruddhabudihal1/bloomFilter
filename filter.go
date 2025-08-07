package main

import (
	"fmt"
)

func firstHashFunction(inp string) int {
	length := len(inp)
	fmt.Println("The legth of the string is ", length)
	if length < 40 && length > 8 {
		length = length % (length / 5)
	}
	for length > 40 {
		length = length / 4
	}
	return length
}

func secondHashFunction(inp string) int {
	count := 0
	for i := 0; i < len(inp) && count < 40; i++ {
		if inp[i] == 'a' || inp[i] == 'A' || inp[i] == '.' || inp[i] == 'o' || inp[i] == 'O' || inp[i] == 'e' || inp[i] == ',' {
			count++
		}
		if inp[i] == 'j' || inp[i] == 'd' {
			count--
		}
	}
	return count
}

func main() {
}
