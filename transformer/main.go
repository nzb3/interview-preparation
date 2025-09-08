package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	input := make(chan int)
	var wg sync.WaitGroup

	go func() {
		for i := 0; i < 10; i++ {
			input <- i
			time.Sleep(100 * time.Millisecond)
		}
		close(input)
	}()

	squaredCh := Transform(input, func(n int) int {
		return n * n
	})

	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range squaredCh {
			fmt.Println(v)
		}
		time.Sleep(150 * time.Millisecond)
		fmt.Println("Consumer: channel closed")
	}()

	wg.Wait()
	fmt.Println("Program completed")
}

func Transform[T any](inputCh <-chan T, action func(T) T) <-chan T {
	outputCh := make(chan T)

	go func() {
		defer close(outputCh)
		for v := range inputCh {
			outputCh <- action(v)
		}
	}()

	return outputCh
}
