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
	// Wait for every stage to finish before draining. Returning early on the
	// first error would close the results channel while other goroutines are
	// still running, panicking them on send ("send on closed channel") and
	// leaving the remaining stages unconverged. The buffered channel has room
	// for every worker, so no goroutine blocks on send.
	group.Wait()
	close(results)
	collected := make([]StageResult, 0, len(workers))
	var firstErr error
	for result := range results {
		collected = append(collected, result)
		if firstErr == nil && result.Err != nil {
			firstErr = result.Err
		}
	}
	return collected, firstErr
}
