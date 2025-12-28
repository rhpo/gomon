package examples

import (
	"fmt"
	"sync"
	"time"

	"gomon/gomon"
)

// ReadersWritersMonitor implements readers/writers with priority to readers
type ReadersWritersMonitor struct {
	monitor    *gomon.Monitor
	nbReaders  int
	writing    bool
	readerCond *gomon.Condition
	writerCond *gomon.Condition
}

// NewReadersWriters creates a readers/writers monitor
func NewReadersWriters() *ReadersWritersMonitor {
	m := gomon.New()
	return &ReadersWritersMonitor{
		monitor:    m,
		nbReaders:  0,
		writing:    false,
		readerCond: m.NewCondition("reader"),
		writerCond: m.NewCondition("writer"),
	}
}

// StartReading requests read access
func (rw *ReadersWritersMonitor) StartReading(readerID int) {
	rw.monitor.Enter()
	defer rw.monitor.Exit()

	rw.nbReaders++
	if rw.writing {
		fmt.Printf("Reader %d waiting...\n", readerID)
		rw.readerCond.Wait()
		rw.readerCond.Signal() // Chain signal for other waiting readers
	}
	fmt.Printf("Reader %d started reading (active readers: %d)\n", readerID, rw.nbReaders)
}

// EndReading releases read access
func (rw *ReadersWritersMonitor) EndReading(readerID int) {
	rw.monitor.Enter()
	defer rw.monitor.Exit()

	rw.nbReaders--
	fmt.Printf("Reader %d finished reading (active readers: %d)\n", readerID, rw.nbReaders)
	if rw.nbReaders == 0 {
		rw.writerCond.Signal()
	}
}

// StartWriting requests write access
func (rw *ReadersWritersMonitor) StartWriting(writerID int) {
	rw.monitor.Enter()
	defer rw.monitor.Exit()

	if rw.nbReaders > 0 || rw.writing {
		fmt.Printf("Writer %d waiting...\n", writerID)
		rw.writerCond.Wait()
	}
	rw.writing = true
	fmt.Printf("Writer %d started writing\n", writerID)
}

// EndWriting releases write access
func (rw *ReadersWritersMonitor) EndWriting(writerID int) {
	rw.monitor.Enter()
	defer rw.monitor.Exit()

	rw.writing = false
	fmt.Printf("Writer %d finished writing\n", writerID)
	if rw.nbReaders > 0 {
		rw.readerCond.Signal()
	} else {
		rw.writerCond.Signal()
	}
}

// RunReadersWritersExample demonstrates the readers/writers pattern
func RunReadersWritersExample() {
	fmt.Println("\n=== Readers/Writers Example ===")
	rw := NewReadersWriters()
	var wg sync.WaitGroup

	// Start 3 readers
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rw.StartReading(id)
			time.Sleep(300 * time.Millisecond) // Simulate reading
			rw.EndReading(id)
		}(i)
	}

	time.Sleep(50 * time.Millisecond)

	// Start 2 writers
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rw.StartWriting(id)
			time.Sleep(200 * time.Millisecond) // Simulate writing
			rw.EndWriting(id)
		}(i)
	}

	wg.Wait()
	fmt.Println("=== Readers/Writers Example Complete ===\n")
}
