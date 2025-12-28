# GoMon - Go Monitor Library

A simplified and complete monitor implementation for Go, based on classical synchronization patterns.

## Features

- **Zero Configuration**: Just import and use - no external setup required
- **Classical Monitor Pattern**: Implements mutual exclusion with condition variables
- **Built-in Examples**: Producer/Consumer, Readers/Writers, Resource Manager, and Rendezvous patterns
- **Thread-Safe**: All operations are automatically synchronized

## Quick Start

```go
package main

import "gomon"

func main() {
    // Create a new monitor
    m := gomon.New()
    
    // Create condition variables
    ready := m.NewCondition("ready")
    
    // Use the monitor
    m.Execute(func() {
        // Your synchronized code here
        ready.Signal()
    })
}
```

## API Reference

### Monitor Operations

- `New()` - Create a new monitor
- `Enter()` - Acquire monitor lock (manual mode)
- `Exit()` - Release monitor lock (manual mode)
- `Execute(fn)` - Run function with automatic lock management
- `NewCondition(name)` - Create a condition variable

### Condition Variable Operations

- `Wait()` - Block until signaled
- `Signal()` - Wake one waiting process (FIFO)
- `Broadcast()` - Wake all waiting processes
- `Empty()` - Check if any process is waiting

## Examples Included

1. **Rendezvous**: Synchronize N processes at a common point
2. **Producer/Consumer**: Bounded buffer with multiple producers/consumers
3. **Readers/Writers**: Multiple readers, exclusive writers
4. **Resource Manager**: Manage K access points to shared resources

## Running Examples

```bash
go run main.go
```

All examples run automatically and demonstrate different monitor patterns.

## Based On

This implementation follows the classical monitor concepts from operating systems theory, including:
- Mutual exclusion for monitor procedures
- Condition variables with wait/signal/empty operations
- FIFO queue management for blocked processes
