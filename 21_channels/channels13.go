package main

import (
	"fmt"
	"sync"
	"time"
)

// Pattern 4: Pub/Sub (Publisher-Subscriber)

type Message struct {
	Topic   string
	Content interface{}
}

type PubSub struct {
	subscribers map[string][]chan Message
	mu          sync.RWMutex
}

func NewPubSub() *PubSub {
	return &PubSub{
		subscribers: make(map[string][]chan Message),
	}
}

func (ps *PubSub) Subscribe(topic string) <-chan Message {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	ch := make(chan Message, 10) // Buffered channel
	ps.subscribers[topic] = append(ps.subscribers[topic], ch)

	return ch
}

func (ps *PubSub) Publish(topic string, content interface{}) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	msg := Message{Topic: topic, Content: content}

	for _, ch := range ps.subscribers[topic] {
		// Non-blocking send
		select {
		case ch <- msg:
		default:
			fmt.Println("Channel full, dropping message")
		}
	}
}

func main() {
	ps := NewPubSub()

	// Subscriber 1
	sub1 := ps.Subscribe("news")
	go func() {
		for msg := range sub1 {
			fmt.Printf("Subscriber 1 [%s]: %v\n", msg.Topic, msg.Content)
		}
	}()

	// Subscriber 2
	sub2 := ps.Subscribe("news")
	go func() {
		for msg := range sub2 {
			fmt.Printf("Subscriber 2 [%s]: %v\n", msg.Topic, msg.Content)
		}
	}()

	// Subscriber 3 (different topic)
	sub3 := ps.Subscribe("sports")
	go func() {
		for msg := range sub3 {
			fmt.Printf("Subscriber 3 [%s]: %v\n", msg.Topic, msg.Content)
		}
	}()

	// Publisher
	go func() {
		for i := 1; i <= 3; i++ {
			ps.Publish("news", fmt.Sprintf("News update %d", i))
			ps.Publish("sports", fmt.Sprintf("Sports score %d", i))
			time.Sleep(500 * time.Millisecond)
		}

		// Close channels after publishing
		// In real implementation, you'd need channel closing logic
	}()

	time.Sleep(3 * time.Second)
}
