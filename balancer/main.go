package main

import (
	"context"
	"errors"
	"time"
)

// базовый код

type Request interface{}
type Response interface{}

type Backend interface {
	Invoke(ctx context.Context, req Request) (res Response, err error)
}

type BackendImpl struct {
}

var _ Backend = &BackendImpl{}

func NewBackend(addr string) BackendImpl {
	return BackendImpl{}
}
func (b BackendImpl) Invoke(ctx context.Context, req Request) (res Response, err error) {
	return struct{}{}, nil
}

// 1 реализовать балансер раунд робин

//
//type Balancer struct {
//	mu       *sync.Mutex
//	backends []Backend
//	curr     int
//}
//
//func NewBalancer(addr ...string) *Balancer {
//	backends := make([]Backend, len(addr))
//	for i, s := range addr {
//		backends[i] = NewBackend(s)
//	}
//	return &Balancer{
//		mu:       new(sync.Mutex),
//		backends: backends,
//		curr:     0,
//	}
//}
//
//func (b *Balancer) Invoke(ctx context.Context, req Request) (res Response, err error) {
//	b.mu.Lock()
//	backend := b.backends[b.curr]
//	b.curr = (b.curr + 1) % len(b.backends)
//	b.mu.Unlock()
//
//	return backend.Invoke(ctx, req)
//}

// 2 добавить ретраи
// 3 распределять нагрузку

const defaultAttemptCount = 3

type BalancedBackend struct {
	Backend
}
type Balancer struct {
	backends chan BalancedBackend
}

func NewBalancer() *Balancer {
	return &Balancer{}
}

func (b *Balancer) Balance(addr ...string) {
	b.backends = make(chan BalancedBackend, len(addr))

	for _, s := range addr {
		go func() {
			b.backends <- BalancedBackend{
				Backend: NewBackend(s),
			}
		}()
	}
}

func (b *Balancer) Stop() {
	close(b.backends)
}

func (b *Balancer) Invoke(ctx context.Context, req Request) (res Response, err error) {
	for {
		backend, ok := <-b.backends
		if !ok {
			return nil, errors.New("balancer stopped")
		}

		for attempt := 0; attempt < defaultAttemptCount; attempt++ {
			res, err = backend.Invoke(ctx, req)
			if err == nil {
				b.backends <- backend
				return res, nil
			}
		}

		go func(backend BalancedBackend) {
			timer := time.NewTimer(2 * time.Minute)
			defer timer.Stop()
			select {
			case <-timer.C:
				b.backends <- backend
			case <-ctx.Done():
				return
			}
		}(backend)
	}
}
