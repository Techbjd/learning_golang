package main

import (
	"fmt"
	"time"
)

// "math/rand"
// "fmt"
// "time"

//send
// func processNum(numChan chan int){
// 	for num :=range numChan{
// 		fmt.Println("processing number",num)
// 	time.Sleep(time.Second*2)
// }
// 	// fmt.Println("processing number",<-numChan)
// }
// func sum(result chan int ,num1 int, num2 int){
// numresult :=num1+num2
// result <-numresult
// }
// func task(done chan bool){
// 	defer func(){done <-true}()
// 	fmt.Println("processing....")
	
// }


func emailSender(emailChain <-chan string ,done chan<- bool){
		defer func(){done <-true}()

	for email:=range emailChain{
fmt.Println("sending email to",email)
time.Sleep(time.Second)
	}
}


func main() {


chan1 :=make(chan int)
chan2 :=make(chan string)

//to get multiple we can use combination or select casse 
go func(){
chan1 <-10
}()


go func(){
chan2<- "pong"
}()


for i:=0 ;i<2; i++{
select {
case cahan1Val:= <-chan1:
fmt.Println("received data from chan1",cahan1Val)
case cahan2Val:= <-chan2:
fmt.Println("received data from chan2",cahan2Val)
}
}











// emailChain :=make(chan string,100)
// done :=make(chan bool)

// go emailSender(emailChain, done)

// for i:=0; i<5;i++ {
// 	emailChain <- fmt.Sprintf("%d@gmail.com",i)
// }
// fmt.Println("done sending")
// close(emailChain)
// <-done












// done :=make (chan bool)
// go task(done )
// <-done//for blocking

// 	result :=make(chan int)
// go sum (result,4,5)

// res :=<- result
// fmt.Println(res)
// 	 numChan := make(chan int)
// 	 go  processNum(numChan)//sending data insie chanel


// for{
// 	numChan <- rand.Intn(100)

// }

//       numChan <-5  
// time.Sleep(5)




	// messageChan := make(chan string) //chan to intialige channel

	
	// messageChan <- "ping"
	// msg := <-messageChan
	// fmt.Println(msg)

}