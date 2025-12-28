package main

import "fmt"

//enumerated types
// type OrderStatus int
type OrderStatus string

const (
	Received OrderStatus ="received"
	Confirmed="confirmed"
	Prepared="prepared"
	Deliverd="delivered"

)


func changeOrderStatus(status OrderStatus) {
	fmt.Println("change order status to",status)
}
func main() {
changeOrderStatus(Received)
}