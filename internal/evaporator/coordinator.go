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
	collected := make([]StageResult, 0, len(workers))
	for index := 0; index < len(workers); index++ {
		result := <-results
		collected = append(collected, result)
		if result.Err != nil {
			close(results)
			return collected, result.Err
		}
	}
	group.Wait()
	close(results)
	return collected, nil
}
