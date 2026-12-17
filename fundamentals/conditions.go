package main

import "fmt"

func main() {
	num := 6

	if num % 2 == 0 {
		fmt.Println("even")
	} else {
		fmt.Println(("odd"))
	}

	var marks int

	fmt.Scan(&marks)

	if marks >= 90 && marks <= 100 {
		fmt.Println("A Grade")
	} else if marks >= 80 && marks < 90 {
		fmt.Println("B Grade")
	} else if marks >= 70 && marks < 80 {
		fmt.Println("C Grade")
	} else if marks >= 60 && marks < 70 {
		fmt.Println("D Grade")
	} else {
		fmt.Println("Fail")
	}
}
