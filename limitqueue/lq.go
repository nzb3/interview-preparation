package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Task func(context.Context) error
type pool struct {
	tasks      chan Task
	wg         *sync.WaitGroup
	maxWorkers int
	maxQueue   int
}

func NewPool(maxWorkers, maxQueue int) *pool {
	return &pool{
		wg:         new(sync.WaitGroup),
		maxWorkers: maxWorkers,
		maxQueue:   maxQueue,
		tasks:      make(chan Task, maxQueue),
	}
}

func (p *pool) AddTask(task Task) {
	go func() {
		p.tasks <- task
	}()
}

func (p *pool) Start(ctx context.Context) <-chan error {
	errCh := make(chan error, p.maxQueue)

	go func() {
		p.wg.Add(p.maxWorkers)
		for i := 0; i < p.maxWorkers; i++ {
			go func() {
				defer func() {
					p.wg.Done()
				}()

				for {
					select {
					case <-ctx.Done():
						return
					case task := <-p.tasks:
						if err := task(ctx); err != nil {
							errCh <- err
						}
					}
				}
			}()
		}
	}()

	go func() {
		p.wg.Wait()
		close(errCh)
	}()

	return errCh
}

func main() {
	tasks := []Task{
		func(ctx context.Context) error {
			fmt.Println("task 1")
			time.Sleep(2 * time.Second)
			return nil
		},
		func(ctx context.Context) error {
			return errors.New("failed task 2")
		},
		func(ctx context.Context) error {
			fmt.Println("task 3")
			time.Sleep(1 * time.Second)
			return nil
		},
		func(ctx context.Context) error {
			fmt.Println("task 4")
			time.Sleep(3 * time.Second)
			return nil
		},
		func(ctx context.Context) error {
			fmt.Println("task 5")
			time.Sleep(1 * time.Second)
			return nil
		},
		func(ctx context.Context) error {
			return errors.New("failed task 6")
		},
	}

	pool := NewPool(3, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for i, task := range tasks {
		fmt.Printf("Adding task %d\n", i+1)
		pool.AddTask(task)
	}

	errCh := pool.Start(ctx)

	for err := range errCh {
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}
