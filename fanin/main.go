package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	// Producer 1
	go func() {
		for i := 0; i < 5; i++ {
			ch1 <- i
			time.Sleep(100 * time.Millisecond)
		}
		close(ch1)
	}()

	// Producer 2
	go func() {
		for i := 10; i < 15; i++ {
			ch2 <- i
			time.Sleep(150 * time.Millisecond)
		}
		close(ch2)
	}()

	out := fanIn(ch1, ch2)

	for v := range out {
		fmt.Println(v)
	}
}

func fanIn[T any](chans ...<-chan T) <-chan T {
	wg := new(sync.WaitGroup)
	wg.Add(len(chans))

	out := make(chan T)
	for _, ch := range chans {

		go func(ch <-chan T) {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
