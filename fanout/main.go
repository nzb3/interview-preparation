package main

import (
	"fmt"
	"sync"
)

func main() {
	input := make(chan int)
	var wg sync.WaitGroup

	// Producer: sends numbers 0-9 to input channel
	go func() {
		for i := 0; i < 100000000000000000; i++ {
			input <- i
		}
		close(input)
	}()

	// Split input channel into 3 output channels
	outputs := splitCh(input, 3)

	// Start consumers for each output channel
	wg.Add(len(outputs))
	for i, ch := range outputs {
		go func(id int, ch <-chan int) {
			defer wg.Done()
			for v := range ch {
				fmt.Printf("Consumer %d received: %d\n", id, v)
			}
			fmt.Printf("Consumer %d: channel closed\n", id)
		}(i, ch)
	}

	wg.Wait()
	fmt.Println("All consumers finished")
}

func splitCh[T any](inputCh <-chan T, n int) []<-chan T {
	outputChs := make([]chan T, 0, n)
	for i := 0; i < n; i++ {
		outputChs = append(outputChs, make(chan T))
	}

	go func() {
		idx := 0
		for v := range inputCh {
			outputChs[idx] <- v
			idx = (idx + 1) % n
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
