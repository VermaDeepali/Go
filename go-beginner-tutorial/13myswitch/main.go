package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Switch case in go lang")

	rand.Seed(time.Now().UnixNano())
	diceNumber := rand.Intn(6) + 1
	fmt.Println("Value of dice is: ", diceNumber)

	switch diceNumber {
	case 1:

		fmt.Println("Dice number is 1 an you can move")
	case 2:

		fmt.Println("You can move 2 spot.")

	case 3:

		fmt.Println("You can move 3 spot.")
		fallthrough // it will print both 3 and 4 case

	case 4:

		fmt.Println("You can move 4 spot.")

	case 5:

		fmt.Println("You can move 5 spot.")

	case 6:

		fmt.Println("You can move 6 spot and roll dice again.")

	default:

		fmt.Println("what was that!")

	}
}
