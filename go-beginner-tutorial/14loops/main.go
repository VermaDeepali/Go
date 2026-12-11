package main

import "fmt"

func main() {
	fmt.Println("Welcome to loops in golang")

	// days := []string{"Sunday", "Tuesday", "Wednesday", "Friday", "Saturday"}

	// for d := 0; d < len(days); d++ {
	// 	fmt.Println("days", days[d])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	// for eacjh
	// for index, day := range days {
	// 	fmt.Printf("index is %v and value is %v\n", index, day)
	// }

	rogueValue := 1

	for rogueValue < 10 {
		if rogueValue == 2 {
			goto lco
		}
		if rogueValue == 5 {
			// break
			rogueValue++
			continue
		}
		fmt.Println(rogueValue)
		rogueValue++
	}
lco:
	fmt.Println("Jump into the lco")
}
