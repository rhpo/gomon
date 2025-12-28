package examples

import (
	"fmt"
	"sync"
	"time"

	"gomon/gomon"
)

// ResourceManager manages K access points to a shared resource
type ResourceManager struct {
	monitor        *gomon.Monitor
	available      int
	capacity       int
	available_cond *gomon.Condition
}

// NewResourceManager creates a resource manager with K access points
func NewResourceManager(capacity int) *ResourceManager {
	m := gomon.New()
	return &ResourceManager{
		monitor:        m,
		available:      capacity,
		capacity:       capacity,
		available_cond: m.NewCondition("available"),
	}
}

// Request requests access to the resource
func (rm *ResourceManager) Request(processID int) {
	rm.monitor.Enter()
	defer rm.monitor.Exit()

	for rm.available == 0 {
		fmt.Printf("Process %d waiting for resource...\n", processID)
		rm.available_cond.Wait()
	}

	rm.available--
	fmt.Printf("Process %d acquired resource (available: %d/%d)\n", processID, rm.available, rm.capacity)
}

// Release releases the resource
func (rm *ResourceManager) Release(processID int) {
	rm.monitor.Enter()
	defer rm.monitor.Exit()

	rm.available++
	fmt.Printf("Process %d released resource (available: %d/%d)\n", processID, rm.available, rm.capacity)
	rm.available_cond.Signal()
}

// RunResourceManagerExample demonstrates resource management
func RunResourceManagerExample() {
	fmt.Println("\n=== Resource Manager Example (3 access points) ===")
	rm := NewResourceManager(3)
	var wg sync.WaitGroup

	// Start 6 processes competing for 3 resources
	for i := 1; i <= 6; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rm.Request(id)
			time.Sleep(time.Duration(200+id*50) * time.Millisecond) // Simulate work
			rm.Release(id)
		}(i)
	}

	wg.Wait()
	fmt.Println("=== Resource Manager Example Complete ===\n")
}
