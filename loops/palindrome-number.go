package main

import "fmt"

func main() {
	var n int

	fmt.Print("Enter a number: ")
	fmt.Scan(&n)

	temp := n
	result := 0

	for temp > 0 {
		result = result*10 + temp%10
		temp /= 10
	}

	if n == result {
		fmt.Println("The number is a palindrome")
	} else {
		fmt.Println("The number is not a palindrome")
	}
}
