package main

import (
	"fmt"
	"runtime"
)

func printRuntimeInfo() {
	fmt.Printf("NumCPU      : %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS  : %d\n", runtime.GOMAXPROCS(0))
	fmt.Println()
}

func main() {
	printRuntimeInfo()
}
