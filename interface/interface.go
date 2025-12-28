package main 
import "fmt"


type paymenter interface{
	pay(ammount float32)
}



type payment struct {
	gateway paymenter

}

func (p payment) makePayment(ammount float32){
// razorpayPaymentGw := razorPay{}
// stripePaymnetGw :=stripe{}
// razorpayPaymentGw.pay(ammount)
// stripePaymnetGw.pay(ammount)
p.gateway.pay(ammount)

}

type razorPay struct {

}


type stripe struct {

}

func (s stripe) pay(ammount float32){
	fmt.Println("making payment using stripe",ammount)
}


func(r razorPay) pay(ammount float32){


	fmt.Println("making payment using razorpay",ammount)
}
type fakePayment struct{}
func (f fakePayment) pay(ammount float32){
	fmt.Println("making payment using fake gateway for testing purpose",ammount)
}


func main() {
// razorpayPaymentGw:=razorPay{}
fakeGw := fakePayment{}
 newPayment:= payment{
	gateway:fakeGw,

 }

 newPayment.makePayment(100)


}