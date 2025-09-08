package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := new(sync.WaitGroup)
	counter := NewSafeCounter()
	countFor := 10
	for i := 0; i <= countFor; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			counter.Inc()
		}()
		go func() {
			defer wg.Done()
			go fmt.Println(counter.Value())
		}()
	}
	wg.Wait()
}

type SafeCounter struct {
	mu      *sync.RWMutex
	counter int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{
		mu: &sync.RWMutex{},
	}
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counter++
}

func (c *SafeCounter) Value() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.counter
}
