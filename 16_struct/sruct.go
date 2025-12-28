package main

import (
	"fmt"
	"time"
)
type customer struct{
	name string
    age int
}

type order struct {
id string 
ammount float32
status string 
createdAt time.Time //nanosecond precession 
customer
}
//constructor
func newOrder (id string ,ammount float32 ,status string )*order{
	myorder := order{
id:"1",
ammount:50.00,
status:"received",
// customer:= customer{
// name:"bijay Dhakal",
// age:14,
// },
}

return &myorder
}


//receiver type
func (o *order) changestatus(status string) {
o.status=status

} 

func (o order) getAmmount()float32 {
return o.ammount

}


func main()  {
	newcustomer:=customer{
		name:"john",
		age:15,
	}

// myorder:=newOrder("1",30.50,"received",)
myorder := order{
id:"1",
ammount:50.00,
status:"received",
customer: newcustomer,
}

fmt.Println("ammount" ,myorder.getAmmount())
myorder.changestatus("conformed")

myorder.createdAt=time.Now()
fmt.Println("order struct",myorder)
}
