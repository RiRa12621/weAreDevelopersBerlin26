package main

import (
	"fmt"
	"sync"
)

func work(id int) {
	fmt.Printf("Job %d\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 8; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()
			work(id)
		}(i)
	}

	wg.Wait()
}
