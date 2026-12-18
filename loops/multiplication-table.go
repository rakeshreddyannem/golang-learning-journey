package main

import "fmt"

func main() {

	var n int

	fmt.Print("Enter a number to generate the multiplication table: ")
	fmt.Scan(&n)

	for i := 1; i <= 10; i++ {
		fmt.Println(n, "*", i, "=", n*i)
	}
}
