package workerpool

import (
	"context"
	"sync"
)

type WorkerPool struct {
	tasks        []Task
	workersCount int
}

func NewPool(tasksToDo []Task, wCount int) WorkerPool {
	return WorkerPool{
		tasks:        tasksToDo,
		workersCount: wCount,
	}
}

func (p *WorkerPool) Run(
	ctx context.Context,
	wg *sync.WaitGroup,
) <-chan Result {

	taskChan := make(chan Task, len(p.tasks))
	resChan := make(chan Result, len(p.tasks))
	for i := range p.workersCount {
		_ = i
		wg.Add(1)
		go worker(ctx, taskChan, resChan, wg)
	}

	for _, task := range p.tasks {
		taskChan <- task
	}
	return resChan
}
