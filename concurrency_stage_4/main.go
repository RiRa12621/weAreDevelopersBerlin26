package main

import (
	"fmt"
	"time"
)

func work(id int) {
	time.Sleep(time.Second)
	fmt.Printf("Job %d\n", id)
}

func main() {
	for i := 1; i <= 8; i++ {
		work(i)
	}
}
