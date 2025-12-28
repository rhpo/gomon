package main

import (
	"fmt"
	"time"

	"gomon/gomon"
)

type Pizza struct {
	monitor  *gomon.Monitor
	notEmpty *gomon.Condition
	notFull  *gomon.Condition

	maxPizza int
	pizzas   []string

	totalMade   int
	totalServed int
}

func Initialize() Pizza {
	p := Pizza{
		monitor:     gomon.New(),
		pizzas:      make([]string, 0),
		maxPizza:    2,
		totalMade:   0,
		totalServed: 0,
	}

	p.notEmpty = p.monitor.NewCondition("notEmpty")
	p.notFull = p.monitor.NewCondition("notFull")

	return p
}

func (p *Pizza) MakePizza() {
	p.monitor.Execute(func() {
		for len(p.pizzas) >= p.maxPizza {
			println("Chef: Waiting for consuming...")
			p.notFull.Wait()
		}

		println("Making pizza... - ", len(p.pizzas))
		p.pizzas = append(p.pizzas, "chickena")
		p.totalMade++
		println("Made pizza! - ", len(p.pizzas))

		p.notEmpty.Signal()
	})
}

func (p *Pizza) TakePizza() {
	p.monitor.Execute(func() {
		if len(p.pizzas) <= 0 {
			println("Consumer: No pizzas, waiting... - ", len(p.pizzas))
			p.notEmpty.Wait()
		}

		println("Consumer: Took pizza - ", len(p.pizzas))
		p.pizzas = p.pizzas[1:]
		p.totalServed++
		p.notFull.Signal()
		println("Consumer: Consumed Pizza! - ", len(p.pizzas))
	})
}

func RunPizzaExample() {
	fmt.Println("\n=== 🍕 Pizza Kitchen Simulator ===")

	pizzaStore := Initialize()

	// Start 2 chefs (producers)
	for i := 1; i <= 2; i++ {
		chefID := i
		go func() {
			for j := 0; j < 8; j++ {
				pizzaStore.MakePizza()
				time.Sleep(time.Duration(300+chefID*50) * time.Millisecond)
			}
		}()
	}

	// Start 3 waiters (consumers)
	for i := 1; i <= 3; i++ {
		waiterID := i
		go func() {
			for j := 0; j < 5; j++ {
				pizzaStore.TakePizza()
				time.Sleep(time.Duration(400+waiterID*30) * time.Millisecond)
			}
		}()
	}

	// Wait for all operations to complete
	time.Sleep(8 * time.Second)

}

func main() {
	RunPizzaExample()
}
