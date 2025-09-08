package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Weather struct {
}

type weatherService interface {
	GetWeather(ctx context.Context, city string) (Weather, error)
	WeatherUpdatesIn() time.Duration
}
type Cache struct {
	m  map[string]Weather
	mu sync.RWMutex
}

func (c *Cache) GetWeather(ctx context.Context, city string) (Weather, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	weather, ok := c.m[city]
	if ok {
		return weather, nil
	}

	return Weather{}, errors.New("not found")
}

func (c *Cache) SetWeather(ctx context.Context, city string, weather Weather, deleteAfter time.Duration) error {
	c.mu.Lock()
	c.m[city] = weather
	c.mu.Unlock()

	go func() {
		select {
		case <-time.After(deleteAfter):
			c.mu.Lock()
			delete(c.m, city)
			c.mu.Unlock()
		case <-ctx.Done():
			return
		}
	}()
	
	return nil
}

type Server struct {
	weatherService weatherService
	cache          Cache
}

func (s *Server) GetWeather(city string) (Weather, error) {
	ctx := context.Background()

	weather, err := s.cache.GetWeather(ctx, city)
	if err == nil {
		return weather, nil
	}

	weather, err = s.weatherService.GetWeather(ctx, city)
	if err != nil {
		return Weather{}, err
	}

	// теоретически пользователю без разницы были ли получены данные из кеша или нет поэтому эту ошибку думаю можно просто логировать
	err = s.cache.SetWeather(ctx, city, weather, s.weatherService.WeatherUpdatesIn())
	if err != nil {
		return Weather{}, err
	}

	return weather, nil
}
