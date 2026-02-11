package main

import (
	"fmt"
	"minitask3/lib"
)

func main() {
	users := []string{
		"John Doe",
		"Jane Smith",
		"Johnny Walker",
		"Michael Jordan",
	}

	var keyword string
	fmt.Print("Enter your name: ")
	fmt.Scanln(&keyword)

	foundUsers := lib.SearchPerson(users, keyword)

	if len(foundUsers) == 0 {
		fmt.Println("Not found")
	} else {
		fmt.Println("Result:")
		for _,name := range foundUsers {
			fmt.Println("-", name)
		}
	}
}
