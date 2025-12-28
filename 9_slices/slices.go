package main
import "fmt"

//slice is most used construct in go
//a slice is a dynamically-sized, flexible view into the elements of an array
//slices are much more common than arrays
func main(){
//P slice is nill						
// var nums []int
// fmt.Println("Slice:",nums)
// fmt.Println(len(nums))


var nums =make([]int ,2,5)
  
nums=append(nums,1)
nums=append(nums,2)
nums=append(nums,3)
nums=append(nums,4)
nums=append(nums,5)
nums=append(nums,6)
nums=append(nums,6)
nums=append(nums,6)
nums=append(nums,6)
nums=append(nums,6)
var nums2 =make([]int ,len(nums))
copy(nums2,nums)
fmt.Println("Copied Slice:",nums2)
fmt.Println("Slice:",nums)
fmt.Println(len(nums))
fmt.Println(cap(nums))
}