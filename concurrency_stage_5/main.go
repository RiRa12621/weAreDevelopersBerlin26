package main

import "fmt"

func work(id int) {
	fmt.Printf("Job %d\n", id)
}

func main() {
	for i := 1; i <= 8; i++ {
		go work(i)
	}
}
