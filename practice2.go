package main

import (
	"fmt"
)

func main() {
	var name string = "sumanth"
	fmt.Print("The name is: ", name)
	var age int = 24
	fmt.Print("\n The age is : ", age)
	var salary float32 = 37000.50
	var isMarried bool = false

	fmt.Print("\n The salary of ", name, " is : ", salary)

	if isMarried {
		fmt.Print("\n The person is married")
	} else {
		fmt.Print("\n The person is not married")
	}
}
