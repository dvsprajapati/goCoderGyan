package main

import (
	"fmt"
	"time"
)

func main() {
	pub := make(chan string)

	sub1 := make(chan string)
	sub2 := make(chan string)

	go func() {
		for msg := range pub {
			sub1 <- msg
			sub2 <- msg
		}
		close(sub1)
		close(sub2)
	}()

	go func() {
		for msg := range sub1 {
			fmt.Println("sub1", msg)
		}
	}()

	go func() {
		for msg := range sub2 {
			fmt.Println("sub2", msg)
		}
	}()

	for i := 0; i <= 10; i++ {
		pub <- fmt.Sprintf("event %d", i)
		time.Sleep(300 * time.Millisecond)
	}
	close(pub)
	time.Sleep(1 * time.Second)
}

// package main

// import (
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Broker struct {
// 	subscribers []chan string
// 	mu          sync.Mutex
// }

// func NewBroker() *Broker {
// 	return &Broker{
// 		subscribers: make([]chan string, 0),
// 	}
// }

// // Subscribe creates a new subscriber channel
// func (b *Broker) Subscribe() chan string {
// 	ch := make(chan string, 5)

// 	b.mu.Lock()
// 	b.subscribers = append(b.subscribers, ch)
// 	b.mu.Unlock()

// 	return ch
// }

// // Publish sends message to all subscribers
// func (b *Broker) Publish(msg string) {
// 	b.mu.Lock()
// 	defer b.mu.Unlock()

// 	for _, sub := range b.subscribers {
// 		sub <- msg
// 	}
// }

// // Close all subscriber channels
// func (b *Broker) Close() {
// 	b.mu.Lock()
// 	defer b.mu.Unlock()

// 	for _, sub := range b.subscribers {
// 		close(sub)
// 	}
// }

// func main() {
// 	broker := NewBroker()

// 	// Create subscribers
// 	sub1 := broker.Subscribe()
// 	sub2 := broker.Subscribe()

// 	// Subscriber goroutines
// 	go func() {
// 		for msg := range sub1 {
// 			fmt.Println("Sub1 received:", msg)
// 		}
// 	}()

// 	go func() {
// 		for msg := range sub2 {
// 			fmt.Println("Sub2 received:", msg)
// 		}
// 	}()

// 	// Publisher
// 	for i := 1; i <= 5; i++ {
// 		broker.Publish(fmt.Sprintf("event-%d", i))
// 		time.Sleep(300 * time.Millisecond)
// 	}

// 	broker.Close()
// 	time.Sleep(time.Second)
// }
