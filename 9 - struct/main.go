package main

import (
	"fmt"
)

type User struct {
	Name string
	age int
	IsActive bool
}

func main() {
	user := User{"Shubham", 24, true}

	fmt.Printf("%+v \n", user)
	fmt.Println(user)
	fmt.Println("Name: ", user.Name)


}