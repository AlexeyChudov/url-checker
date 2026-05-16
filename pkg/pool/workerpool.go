package pool

import (
	"context"
	"sync"
)

func RunPool[J any, R any](
	ctx context.Context,
	jobs []J,
	workers int,
	fn func(context.Context, J) R,
) []R {

	if len(jobs) == 0 {
		return nil
	}

	jobsChan := make(chan J, len(jobs))
	resChan := make(chan R, len(jobs))
	results := make([]R, 0, len(jobs))
	var wg sync.WaitGroup

	for _, j := range jobs {
		jobsChan <- j
	}
	close(jobsChan)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobsChan {
				select {
				case <-ctx.Done():
					return
				default:
					res := fn(ctx, job)
					resChan <- res
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(resChan)
	}()

	for r := range resChan {
		results = append(results, r)
	}
	return results

}
