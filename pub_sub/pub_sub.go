package pubsub

import "sync"

type Broker struct {
	mu     sync.Mutex
	topics map[string]map[chan string]struct{}
}

func (b *Broker) Subscribe(topic string) (<-chan string, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.topics == nil {
		b.topics = make(map[string]map[chan string]struct{})
	}
	if b.topics[topic] == nil {
		b.topics[topic] = make(map[chan string]struct{})
	}
	ch := make(chan string, 1)
	b.topics[topic][ch] = struct{}{}
	unsubscribe := sync.OnceFunc(func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.topics[topic], ch)
		if len(b.topics[topic]) == 0 {
			delete(b.topics, topic)
		}
		close(ch)
	})
	return ch, unsubscribe
}

func (b *Broker) Publish(topic, message string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	delivered := 0
	for ch := range b.topics[topic] {
		select {
		case ch <- message:
			delivered++
		default:
		}
	}
	return delivered
}
