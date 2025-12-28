package main

import "fmt"

//use generic 

func printSlice[T comparable , V string] (items[]T,names V) {
	for _, item := range items {
		fmt.Println(item,names)
	}

}

//lifo
type Stack[T any] struct{
	element []T
}


func main(){
/*	nums :=[]int{1,2,3 ,4,5,6}
   names :=[]string{"golang","typescript"}
	printSlice(names)
	printSlice(nums) */
	myStack :=Stack[int]{
		element: []int{1,2,3},
		
	}
	fmt.Println(myStack)
}