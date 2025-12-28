package main

import "fmt"
//by value passed
func ChangeNum(num *int) {
	*num = 5
	fmt.Println("in ChangeNUmber", *num)
}


func main(){
num := 1
ChangeNum(&num)
fmt.Println("After changeNumber in main ",num)
}