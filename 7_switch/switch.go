package main 

import "fmt"
import "time"


func main(){
	i:=5
	switch i{
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("other")
	}


	//multiple condition switch
	switch time.Now().Weekday(){
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	}

	//type switch
	whoami:=func(i interface{}){
		switch v:=i.(type){
		case int:
			fmt.Printf("I'm an int and my value is %d\n",v)
		case string:
			fmt.Printf("I'm a string and my value is %s\n",v)
		default:
			fmt.Printf("I don't know my type. My value is %v\n",v)
		}
	}
	whoami("jwj")
}