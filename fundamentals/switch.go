package main

import "fmt"

func main() {
	var (
		choice string
		num1 int
		num2 int
	)
	fmt.Scan(&num1, &num2, &choice)

	switch choice {
	case "+" :
		fmt.Println(num1 + num2)
	case "-":
		fmt.Println(num1 - num2)
	case "*" :
		fmt.Println(num1 * num2)
	case "/":
		if(num2 <= 0){
			fmt.Println("Division is not possible")
		} else {
			fmt.Println(num1 / num2)
		}

	case "%" :
		if(num2 <= 0){
			fmt.Println("Division is not possible")
		} else {
			fmt.Println(num1 % num2)
		}
	}
	
}