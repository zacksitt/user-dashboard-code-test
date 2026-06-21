package audit

import (
	"context"
	"log"
	"sync"
	"time"
)

type Publisher interface {
	Publish(event LogEvent)
	Close(timeout time.Duration)
}

type ChannelPublisher struct {
	ch      chan LogEvent
	repo    Repository
	workers int
	wg      sync.WaitGroup
	done    chan struct{}
}

func NewChannelPublisher(bufferSize, workerCount int, repo Repository) *ChannelPublisher {
	p := &ChannelPublisher{
		ch:      make(chan LogEvent, bufferSize),
		repo:    repo,
		workers: workerCount,
		done:    make(chan struct{}),
	}

	for i := 0; i < workerCount; i++ {
		p.wg.Add(1)
		go p.worker()
		_ = i
	}

	return p
}

func (p *ChannelPublisher) Publish(event LogEvent) {
	select {
	case p.ch <- event:
	default:
		p.ch <- event
	}
}

func (p *ChannelPublisher) worker() {
	defer p.wg.Done()
	for event := range p.ch {
		p.persistWithRetry(event)
	}
}

func (p *ChannelPublisher) persistWithRetry(event LogEvent) {
	logEntry := &UserLog{
		UserID:    event.UserID,
		Event:     event.Event,
		Data:      event.Data,
		CreatedAt: time.Now().UTC(),
	}

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := p.repo.Insert(ctx, logEntry)
		cancel()
		if err == nil {
			return
		}
		lastErr = err
		time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
	}
	log.Printf("failed to persist log event %s: %v", event.Event, lastErr)
}

func (p *ChannelPublisher) Close(timeout time.Duration) {
	close(p.ch)
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(timeout):
		log.Println("log worker drain timed out")
	}
	close(p.done)
}

func (p *ChannelPublisher) Channel() chan LogEvent {
	return p.ch
}
