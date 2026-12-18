package main

import "fmt"

func main() {
	var n int

	fmt.Print("Enter a number: ")

	fmt.Scan(&n)

	fmt.Print("Even numbers: ")

	for i := 1; i <= n; i++ {
		if i&1 == 0 {
			fmt.Print(i, " ")
		}
	}

	fmt.Println()
	fmt.Print("odd numbers: ")

	for j := 1; j <= n; j++ {
		if j&1 == 1 {
			fmt.Print(j, " ")
		}
	}
}
