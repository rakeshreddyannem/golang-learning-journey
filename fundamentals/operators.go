/*
types of operators :-

arithemetic operators -> +, -, *, %, /, ++, --
comparision operators -> <, >, <=, >=, ==, !=
logical operators ->   &&, ||, !
bitwise operators ->   |, &, ^, !, >>, <<

*/

package main

import "fmt"

func main() {
	a, b := 2, 10

	fmt.Println(a+b, a-b, a*b, a/b, a%b)

	celsius := 90

	fahrenheit := (float64(celsius) * 1.8) + 32

	fmt.Println(fahrenheit)

}