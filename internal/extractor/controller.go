package extractor

import (
	"errors"
	"sync"
	"time"
)

type Controller struct {
	state *StateMachine
	mu sync.Mutex
	feedValve bool
	drainValve bool
	agitator bool
}

func NewController(state *StateMachine) (*Controller, error) {
	if state == nil {
		return nil, errors.New("extractor state machine is required")
	}
	return &Controller{state: state}, nil
}

func (c *Controller) Fill(campaignID string, now time.Time) error {
	c.mu.Lock()
	if c.feedValve || c.drainValve {
		c.mu.Unlock()
		return errors.New("extractor valves are not in fill position")
	}
	c.feedValve = true
	c.agitator = false
	c.mu.Unlock()
	if err := c.state.Transition(StateFilling, campaignID, now); err != nil {
		c.mu.Lock()
		c.feedValve = false
		c.mu.Unlock()
		return err
	}
	return nil
}

func (c *Controller) Extract(campaignID string, now time.Time) error {
	c.mu.Lock()
	if !c.feedValve || c.drainValve {
		c.mu.Unlock()
		return errors.New("extractor is not filled")
	}
	c.feedValve = false
	c.agitator = true
	c.mu.Unlock()
	if err := c.state.Transition(StateExtracting, campaignID, now); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Drain(campaignID string, now time.Time) error {
	c.mu.Lock()
	if !c.agitator {
		c.mu.Unlock()
		return errors.New("extractor is not running")
	}
	c.agitator = false
	c.drainValve = true
	c.mu.Unlock()
	return c.state.Transition(StateDraining, campaignID, now)
}

func (c *Controller) Stop(campaignID string, now time.Time) error {
	c.mu.Lock()
	c.feedValve = false
	c.drainValve = false
	c.agitator = false
	c.mu.Unlock()
	return c.state.Transition(StateStopped, campaignID, now)
}

func (c *Controller) Reset(now time.Time) error {
	return c.state.Transition(StateIdle, "", now)
}

func (c *Controller) Snapshot() Snapshot {
	return c.state.Snapshot()
}

func (c *Controller) ValveStatus() (bool, bool, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.feedValve, c.drainValve, c.agitator
}
