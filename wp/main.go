package main

import (
	"sync"
	"time"
)

func StartWorkerPool(jobs <-chan int, workers int) {
	wg := new(sync.WaitGroup)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				_ = job
				time.Sleep(time.Second)
			}
		}()
	}

	wg.Wait()
}
