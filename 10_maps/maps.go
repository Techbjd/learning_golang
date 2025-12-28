package main

import "fmt"

func main() {
	// m := make(map[string]string)
	// //setting an elementconst
	// m["name"] = "golang"
	// m["area"]="backend"

	// fmt.Println(m["name"])
	// fmt.Println(m["phone"])

	// delete(m,"name")
	// fmt.Println(m)40

	m:=map[string]int{"price":40}
	fmt.Println(m)

	v,ok :=m["price"]
  fmt.Println(v)
	if ok {
		fmt.Println("all ok")
	} else {
		fmt.Println("not ok")
	}


}
