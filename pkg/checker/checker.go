package checker

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type UrlResult struct {
	Url    string
	Status int
	Err    error
	Ping   time.Duration
}

func Check(ctx context.Context, urlToCheck string) UrlResult {
	res := UrlResult{
		Url: urlToCheck,
	}
	start := time.Now()
	resp, err := http.Get(urlToCheck)
	if err != nil {
		return UrlResult{
			Err: fmt.Errorf("failed to make http request, %v", err),
		}
	}
	res.Status = resp.StatusCode
	res.Ping = time.Since(start)
	return res
}
