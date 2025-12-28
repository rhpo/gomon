package examples

import (
	"fmt"
	"gomon/gomon"
	"sync"
	"time"
)

// ProducerConsumerMonitor implements the producer/consumer pattern
type ProducerConsumerMonitor struct {
	monitor  *gomon.Monitor
	buffer   []int
	capacity int
	count    int
	notEmpty *gomon.Condition
	notFull  *gomon.Condition
}

// NewProducerConsumer creates a producer/consumer monitor with given buffer capacity
func NewProducerConsumer(capacity int) *ProducerConsumerMonitor {
	m := gomon.New()
	return &ProducerConsumerMonitor{
		monitor:  m,
		buffer:   make([]int, capacity),
		capacity: capacity,
		count:    0,
		notEmpty: m.NewCondition("notEmpty"),
		notFull:  m.NewCondition("notFull"),
	}
}

// Deposit adds an item to the buffer (called by producer)
func (pc *ProducerConsumerMonitor) Deposit(item int, producerID int) {
	pc.monitor.Enter()
	defer pc.monitor.Exit()

	// Wait while buffer is full
	for pc.count == pc.capacity {
		fmt.Printf("Producer %d waiting (buffer full)\n", producerID)
		pc.notFull.Wait()
	}

	// Add item to buffer
	pc.buffer[pc.count] = item
	pc.count++
	fmt.Printf("Producer %d deposited %d (count: %d/%d)\n", producerID, item, pc.count, pc.capacity)

	// Signal that buffer is not empty
	pc.notEmpty.Signal()
}

// Withdraw removes an item from the buffer (called by consumer)
func (pc *ProducerConsumerMonitor) Withdraw(consumerID int) int {
	pc.monitor.Enter()
	defer pc.monitor.Exit()

	// Wait while buffer is empty
	for pc.count == 0 {
		fmt.Printf("Consumer %d waiting (buffer empty)\n", consumerID)
		pc.notEmpty.Wait()
	}

	// Remove item from buffer
	pc.count--
	item := pc.buffer[pc.count]
	fmt.Printf("Consumer %d withdrew %d (count: %d/%d)\n", consumerID, item, pc.count, pc.capacity)

	// Signal that buffer is not full
	pc.notFull.Signal()

	return item
}

// RunProducerConsumerExample demonstrates the producer/consumer pattern
func RunProducerConsumerExample() {
	fmt.Println("\n=== Producer/Consumer Example (Buffer size: 3) ===")
	pc := NewProducerConsumer(3)
	var wg sync.WaitGroup

	// Start 2 producers
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				item := id*100 + j
				pc.Deposit(item, id)
				time.Sleep(150 * time.Millisecond)
			}
		}(i)
	}

	// Start 2 consumers
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				pc.Withdraw(id)
				time.Sleep(200 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("=== Producer/Consumer Example Complete ===\n")
}
