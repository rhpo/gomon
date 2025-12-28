package examples

import (
	"fmt"
	"sync"
	"time"

	"gomon/gomon"
)

// RendezvousMonitor implements a rendezvous point for N processes
type RendezvousMonitor struct {
	monitor *gomon.Monitor
	n       int
	count   int
	allHere *gomon.Condition
}

// NewRendezvous creates a rendezvous monitor for N processes
func NewRendezvous(n int) *RendezvousMonitor {
	m := gomon.New()
	return &RendezvousMonitor{
		monitor: m,
		n:       n,
		count:   0,
		allHere: m.NewCondition("allHere"),
	}
}

// Arrive is called by each process when it reaches the rendezvous point
func (r *RendezvousMonitor) Arrive(id int) {
	r.monitor.Enter()
	defer r.monitor.Exit()

	r.count++
	fmt.Printf("Process %d arrived (count: %d/%d)\n", id, r.count, r.n)

	if r.count < r.n {
		r.allHere.Wait()
	} else {
		fmt.Println("All processes arrived! Releasing all...")
		r.allHere.Broadcast()
	}
}

// RunRendezvousExample demonstrates the rendezvous pattern
func RunRendezvousExample() {
	fmt.Println("\n=== Rendezvous Example (N=5) ===")
	const N = 5
	rdv := NewRendezvous(N)
	var wg sync.WaitGroup

	for i := 1; i <= N; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Simulate different arrival times
			time.Sleep(time.Duration(id*100) * time.Millisecond)
			rdv.Arrive(id)
			fmt.Printf("Process %d passed the rendezvous point\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("=== Rendezvous Example Complete ===\n")
}
