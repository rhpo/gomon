package gomon

import (
	"sync"
)

type Condition struct {
	mu      *sync.Mutex
	cond    *sync.Cond
	waiting int
}

type Monitor struct {
	mu         sync.Mutex
	conditions map[string]*Condition
}

func New() *Monitor {
	return &Monitor{
		conditions: make(map[string]*Condition),
	}
}

// Enter acquires the monitor lock (for manual lock management)
func (m *Monitor) Enter() {
	m.mu.Lock()
}

// Exit releases the monitor lock (for manual lock management)
func (m *Monitor) Exit() {
	m.mu.Unlock()
}

// NewCondition creates a new condition variable within the monitor
func (m *Monitor) NewCondition(name string) *Condition {
	c := &Condition{
		mu:      &m.mu,
		cond:    sync.NewCond(&m.mu),
		waiting: 0,
	}
	m.conditions[name] = c
	return c
}

// GetCondition retrieves an existing condition by name
func (m *Monitor) GetCondition(name string) *Condition {
	return m.conditions[name]
}

// Wait blocks the calling process on this condition
// The monitor lock is released while waiting and reacquired before returning
func (c *Condition) Wait() {
	c.waiting++
	c.cond.Wait()
	c.waiting--
}

// Signal wakes up one process blocked on this condition (FIFO order)
// If no process is waiting, the signal is lost (no memorization)
func (c *Condition) Signal() {
	if c.waiting > 0 {
		c.cond.Signal()
	}
}

// Broadcast wakes up all processes blocked on this condition
func (c *Condition) Broadcast() {
	if c.waiting > 0 {
		c.cond.Broadcast()
	}
}

// Empty returns true if no process is blocked on this condition
func (c *Condition) Empty() bool {
	return c.waiting == 0
}

// Execute runs a function with the monitor lock automatically acquired
func (m *Monitor) Execute(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn()
}
