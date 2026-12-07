package main

import "fmt"

func main() {
	deepali := User{"deepali", "deep@rew.io", true, 14}
	fmt.Println("deep", deepali)
	fmt.Printf("deepali details are: %+v\n", deepali)
	fmt.Printf("name is %v, age is %v\n", deepali.Name, deepali.Age)

	deepali.GetStatus()
	deepali.NewMail()
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("Is user active: ", u.Status)
}

func (u User) NewMail() {
	u.Email = "deep@go.io"
	fmt.Println("Email of this user is: ", u.Email)
}
