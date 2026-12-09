package main

import "fmt"

func main() {
	fmt.Println("Welcome to function in the golang")

	greeter()

	result := adder(3, 4)
	fmt.Println(result)

	proRes, myMessage := proAdder(2, 3, 4, 5, 6)
	fmt.Println(proRes)
	fmt.Println(myMessage)
}

func adder(valOne int, valTwo int) int {
	return valOne + valTwo
}

func proAdder(values ...int) (int, string) {
	total := 0
	for _, val := range values {
		total += val
	}
	return total, "Hi pro result function"
}

func greeter() {
	fmt.Println("Namaste Golang")
}
