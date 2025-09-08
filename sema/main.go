package main

import (
	"sync"
)

func main() {

}

func RunLimited(tasks []func(), limit int) {
	wg := new(sync.WaitGroup)

	sema := make(chan struct{}, limit)

	for _, task := range tasks {
		wg.Add(1)

		go func(task func()) {
			sema <- struct{}{}
			defer func() {
				wg.Done()
				<-sema
			}()

			task()
		}(task)
	}

	wg.Wait()
}
