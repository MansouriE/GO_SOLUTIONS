package main

import (
	"fmt"
	"time"
)

func main() {
	const N = 100_000_000 // nombre de  répétitions
	start := time.Now()

	sum := 0
	for i := 0; i < N; i++ {
		sum += 2 + 2
	}

	temp := time.Since(start)
	fmt.Printf("Temps Go : %s\n", temp)
}