package workerpool

import (
	"context"
	"fmt"
	"sync"
)

func worker(ctx context.Context, taskCh <-chan Task, resultCh chan<- Result, wg *sync.WaitGroup) error {
	defer wg.Done()
	task := <-taskCh
	res, err := task.Fn()
	resultCh <- res
	if err != nil {
		return fmt.Errorf("failed to execute task: %v", err)
	}
	return nil
}
