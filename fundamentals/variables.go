/*variable are declared as of two types i.e.
explicit type -> using var and const keywords
			->  const/var variableName datatype = value
			-> const/var variableName = value
			->
implicit type -> using  variableName := value
*/

package main

import "fmt"

func main() {

	var a = "Rakesh"

	fmt.Println(a);

	//variable declaration using var keyword
	var x int = 2
	var y int = 8

	fmt.Println(x, y)

	//using const keyword
	const num int = 10

	fmt.Println(num)

	//with implicit assignment

	age := 20

	fmt.Println(age)




}