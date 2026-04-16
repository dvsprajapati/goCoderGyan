/**
In the publish–subscribe pattern, one or more goroutines act as publishers sending messages,
and multiple subscribers listen for those messages. Channels make this simple and efficient.

In GO : Once a message is received by one goroutine, it’s gone.

Enables event-driven communication.

Ideal for notifications, logging systems, and distributed message passing.

Publisher sends messages (events)
Subscribers receive messages
Publisher doesn’t know who subscribers are (loose coupling

Features:
Multiple subscribers
Broadcast message to all
Non-blocking safe (buffered channels)
Unsubscribe supported
*/

package main

import (
	"fmt"
	"sync"
	"time"
)

type PubSub struct {
	id   int
	subs map[int]chan string
	mu   sync.RWMutex
}

func NewPubSub() *PubSub {
	return &PubSub{
		subs: make(map[int]chan string),
	}
}

// Subscribe returns subscriber id + channel
func (ps *PubSub) Subscribe() (int, <-chan string) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	ps.id++
	ch := make(chan string, 5) // buffered to avoid blocking
	ps.subs[ps.id] = ch
	return ps.id, ch
}

// Unsubscribe removes subscriber
func (ps *PubSub) Unsubscribe(id int) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if ch, ok := ps.subs[id]; ok {
		close(ch)
		delete(ps.subs, id)
	}
}

// Publish sends msg to all subscribers
func (ps *PubSub) Publish(msg string) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	for _, ch := range ps.subs {
		// non-blocking send (drop msg if slow subscriber)
		select {
		case ch <- msg:
			fmt.Println("Send message to channel")
		default:
			// continue
		}
	}
}

func main() {
	ps := NewPubSub()

	// Subscriber 1
	id1, ch1 := ps.Subscribe()
	go func() {
		for msg := range ch1 {
			fmt.Println("Sub1:", msg)
		}
	}()

	// Subscriber 2
	id2, ch2 := ps.Subscribe()
	go func() {
		for msg := range ch2 {
			fmt.Println("Sub2:", msg)
		}
	}()

	ps.Publish("Hello")
	ps.Publish("Go Pub/Sub")

	time.Sleep(500 * time.Millisecond)

	ps.Unsubscribe(id1)

	ps.Publish("Only Sub2 will receive this")

	time.Sleep(500 * time.Millisecond)

	ps.Unsubscribe(id2)
}
