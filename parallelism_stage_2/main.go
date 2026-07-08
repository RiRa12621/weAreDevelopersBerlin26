package main

import (
	"fmt"
	"sync"
)

func work(id int) {
	var sum uint64

	for i := uint64(0); i < 1_000_000_000_0; i++ {
		sum += i
	}

	fmt.Printf("Job %d done: %d\n", id, sum)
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
