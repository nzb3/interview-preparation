package main

import "context"

// 1. написать функцию которая делает запрос на поступающий сервер и отправляет результат в канал для результатов
// 2. запросы должны отправляться на сервера паралельно но не больше чем на пять серверов одновременно
func main() {

}

type Result interface{}
type Server interface {
	SendData(context.Context, []byte) (Result, error)
}

func SendDataToServers(ctx context.Context, servers <-chan Server, data []byte) (<-chan Result, <-chan error) {
	const maxParallel = 5

	results := make(chan Result)
	errs := make(chan error)

	go func() {
		defer func() {
			close(results)
			close(errs)
		}()

		sema := make(chan struct{}, maxParallel)
		defer close(sema)

		for server := range servers {
			select {
			case <-ctx.Done():
				return
			case sema <- struct{}{}:
				go func() {
					defer func() {
						<-sema
					}()
					result, err := server.SendData(ctx, data)
					if err != nil {
						errs <- err
						return
					}
					results <- result
				}()
			}
		}
	}()

	return results, errs
}
