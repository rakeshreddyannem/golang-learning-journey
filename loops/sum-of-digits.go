package main

import "fmt"

func main() {
	var n int

	fmt.Print("Enter a number: ")

	fmt.Scan(&n)

	var result int

	for n > 0 {
		result += n % 10
		n /= 10
	}

	fmt.Println("Sum of digits is: ", result)

}
