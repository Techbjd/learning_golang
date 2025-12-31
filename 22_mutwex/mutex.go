package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int 
	mu sync.Mutex  ///for one time one goroutine can change the data so no race condition 
	
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func (){
p.mu.Lock()
 wg.Done()
	}()
	 p.mu.Unlock()
	p.views += 1
	
}

func main() {
//we use mutex to lock the alike variable


	var wg sync.WaitGroup
	mypost := post{views: 0}
	//for concurent request
	for i:=0 ;i<100 ;i++{
		wg.Add(1)
    go mypost.inc(&wg)
	}
	wg.Wait()
	

	fmt.Println(mypost.views)
}