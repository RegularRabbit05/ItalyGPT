package util

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

func RandomPastaImage(search string, filter string, ctx context.Context) (string, error) {
	type Meal struct {
		IDMeal       string `json:"idMeal"`
		StrMeal      string `json:"strMeal"`
		StrMealThumb string `json:"strMealThumb"`
	}

	type MealsResponse struct {
		Meals []Meal `json:"meals"`
	}

	urls := []string{search, filter}

	client := &http.Client{Timeout: 3 * time.Second}
	byID := make(map[string]Meal)
	var mu sync.Mutex
	var wg sync.WaitGroup
	errs := make(chan error, len(urls))

	for _, rawURL := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
			if err != nil {
				errs <- err
				return
			}
			req.Header.Set("Cache-Control", "no-store")

			resp, err := client.Do(req)
			if err != nil {
				errs <- err
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				errs <- fmt.Errorf("unexpected status %d from %s", resp.StatusCode, u)
				return
			}

			var payload MealsResponse
			if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
				errs <- err
				return
			}

			mu.Lock()
			for _, m := range payload.Meals {
				if m.IDMeal != "" {
					byID[m.IDMeal] = m
				}
			}
			mu.Unlock()
		}(rawURL)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		return "", err
	}

	pool := make([]Meal, 0, len(byID))
	for _, m := range byID {
		pool = append(pool, m)
	}
	if len(pool) == 0 {
		return "", fmt.Errorf("no pasta meals returned")
	}

	pick := pool[rand.IntN(len(pool))]
	return pick.StrMealThumb, nil
}
