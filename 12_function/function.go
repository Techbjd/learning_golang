package main

import "fmt"



// func add(a int, b int) int {
// 	return a + b
// }

// func getLanguage() (string,string,string) {
// 	return "golang","javascript","c"
// }

func processIt()  func(a int)int {
	return func(a int) int {
return  4
	}
}

func main() {
	// result := add(3, 5)
	// println(result)

	// lang1,lang2,lang3 :=getLanguage()
	// fmt.Println(lang1,lang2,lang3)44
	// fn := func(a int) int {
	// 	return 2
	// }
fm := processIt()

fmt.Println(fm(6))
}