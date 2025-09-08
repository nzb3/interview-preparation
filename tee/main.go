package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	input := make(chan int)
	var wg sync.WaitGroup

	// Producer: sends numbers 0-9 to input channel
	go func() {
		for i := 0; i < 10; i++ {
			input <- i
			time.Sleep(100 * time.Millisecond) // Simulate work
		}
		close(input)
	}()

	// Create 3 output channels using Tee
	outputs := Tee(input, 3)

	// Start consumers for each output channel
	wg.Add(len(outputs))
	for i, ch := range outputs {
		go func(id int, ch <-chan int) {
			defer wg.Done()
			for v := range ch {
				// Simulate different processing speeds
				if id == 1 {
					time.Sleep(300 * time.Millisecond) // Slow consumer
				}
				fmt.Printf("Consumer %d received: %d\n", id, v)
			}
			fmt.Printf("Consumer %d: channel closed\n", id)
		}(i, ch)
	}

	wg.Wait()
	fmt.Println("All consumers finished")
}

func Tee[T any](inputCh <-chan T, n int) []<-chan T {
	outputChs := make([]chan T, 0, n)
	for i := 0; i < n; i++ {
		outputChs = append(outputChs, make(chan T))
	}

	go func() {
		for v := range inputCh {
			for _, ch := range outputChs {
				ch <- v
			}
		}

		for _, ch := range outputChs {
			close(ch)
		}
	}()

	resultChs := make([]<-chan T, 0, n)
	for _, ch := range outputChs {
		resultChs = append(resultChs, ch)
	}

	return resultChs
}
