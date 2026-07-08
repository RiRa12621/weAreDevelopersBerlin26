package main

import "fmt"

func work(id int) {
	fmt.Printf("Job %d\n", id)
}

func main() {
	work(1)
}
