package evaporator

import (
	"context"
	"errors"
	"sync"
)

type Coordinator struct{}

func NewCoordinator() *Coordinator {
	return &Coordinator{}
}

func (c *Coordinator) Run(ctx context.Context, workers []*StageWorker) ([]StageResult, error) {
	if len(workers) == 0 {
		return nil, errors.New("evaporator requires stage workers")
	}
	results := make(chan StageResult, len(workers))
	var group sync.WaitGroup
	group.Add(len(workers))
	for _, worker := range workers {
		current := worker
		go func() {
			defer group.Done()
			results <- current.Run(ctx)
		}()
	}
	go func() {
		group.Wait()
		close(results)
	}()
	collected := make([]StageResult, 0, len(workers))
	var first error
	for result := range results {
		collected = append(collected, result)
		if first == nil && result.Err != nil {
			first = result.Err
		}
	}
	return collected, first
}
