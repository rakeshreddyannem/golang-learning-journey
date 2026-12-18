package main

import "fmt"

func main() {
	var num int

	fmt.Print("Enter a number to reverse: ")

	fmt.Scan(&num)

	result := 0

	for num > 0 {
		result = result*10 + num%10
		num /= 10
	}

	fmt.Println("The reversed number is ", result)
}
