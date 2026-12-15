package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Print("Welcome to Go Pramming")
	fmt.Print("\n Please enter the person detais")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("\n Enter Employee Name :")
	name, _ := reader.ReadString('\n')

	fmt.Print("\n Enter Employee Age :")
	age, _ := reader.ReadString('\n')

	fmt.Print("\n Enter Employee salary :")
	salary, _ := reader.ReadString('\n')

	fmt.Print("\n Enter Employee marital status if maried type Y or unmarried type N:")
	isMarried, _ := reader.ReadString('\n')

	fmt.Print("\n The name is : ", name)
	fmt.Print("\n The age is : ", age)
	fmt.Print("\n The salary is : ", salary)

	if isMarried == "Y" {
		fmt.Print("\n The person is married")
	} else {
		fmt.Print("\n The person is not married")
	}

}
