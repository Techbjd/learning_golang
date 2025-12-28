package main

import "fmt"

func main() {
	age := 20

	if age > 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a minor")
	}
	// var role="admin"
	var role="user"
	var hasPermisssion=false
	if role == "admin" || hasPermisssion{
		fmt.Println("yes")
	} else 
	{
		fmt.Println("no")
	}
}
