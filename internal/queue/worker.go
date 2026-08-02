package queue

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// MessageHandler is a function that processes incoming messages
type MessageHandler func(ctx context.Context, msg *IncomingMessage) error

// OutgoingHandler is a function that sends outgoing messages
type OutgoingHandler func(ctx context.Context, msg *OutgoingMessage) error

// Worker processes messages from the queue
type Worker struct {
	queue           *MessageQueue
	incomingHandler MessageHandler
	outgoingHandler OutgoingHandler
	stopCh          chan struct{}
	wg              sync.WaitGroup
	numWorkers      int
}

// NewWorker creates a new queue worker
func NewWorker(queue *MessageQueue) *Worker {
	return &Worker{
		queue:      queue,
		stopCh:     make(chan struct{}),
		numWorkers: 5, // Run 5 concurrent workers
	}
}

// SetIncomingHandler sets the handler for incoming messages
func (w *Worker) SetIncomingHandler(handler MessageHandler) {
	w.incomingHandler = handler
}

// SetOutgoingHandler sets the handler for outgoing messages
func (w *Worker) SetOutgoingHandler(handler OutgoingHandler) {
	w.outgoingHandler = handler
}

// Start begins processing messages from the queues
func (w *Worker) Start(ctx context.Context) {
	// Start multiple incoming message workers for concurrent processing
	if w.incomingHandler != nil {
		for i := 0; i < w.numWorkers; i++ {
			w.wg.Add(1)
			go w.processIncoming(ctx, i)
		}
		log.Printf("Started %d incoming message workers", w.numWorkers)
	}

	// Start outgoing message worker
	if w.outgoingHandler != nil {
		w.wg.Add(1)
		go w.processOutgoing(ctx)
	}

	log.Println("Queue worker started")
}

// Stop gracefully stops the worker
func (w *Worker) Stop() {
	close(w.stopCh)
	w.wg.Wait()
	log.Println("Queue worker stopped")
}

func (w *Worker) processIncoming(ctx context.Context, workerID int) {
	defer w.wg.Done()

	for {
		select {
		case <-w.stopCh:
			return
		case <-ctx.Done():
			return
		default:
			msg, err := w.queue.PopIncoming(ctx, 1*time.Second)
			if err != nil {
				// Don't log timeout errors
				if err.Error() != "timeout waiting for message" && err.Error() != "redis: nil" {
					log.Printf("[Worker %d] Error popping incoming message: %v", workerID, err)
				}
				continue
			}

			if msg == nil {
				continue
			}

			log.Printf("[Worker %d] Got message from queue: %s (user: %s)", workerID, msg.MessageID, msg.LineUserID)
			func() {
				defer func() {
					if r := recover(); r != nil {
						reason := fmt.Sprintf("panic: %v", r)
						log.Printf("[Worker %d] Recovered panic processing message %s: %v", workerID, msg.MessageID, r)
						if dlqErr := w.queue.PushIncomingToDLQ(ctx, msg, reason); dlqErr != nil {
							log.Printf("[Worker %d] Failed to push to DLQ: %v", workerID, dlqErr)
						}
					}
				}()
				if err := w.incomingHandler(ctx, msg); err != nil {
					log.Printf("[Worker %d] Error processing message %s: %v", workerID, msg.MessageID, err)
					if dlqErr := w.queue.PushIncomingToDLQ(ctx, msg, err.Error()); dlqErr != nil {
						log.Printf("[Worker %d] Failed to push to DLQ: %v", workerID, dlqErr)
					}
				} else {
					log.Printf("[Worker %d] Successfully processed message: %s", workerID, msg.MessageID)
				}
			}()
		}
	}
}

func (w *Worker) processOutgoing(ctx context.Context) {
	defer w.wg.Done()

	for {
		select {
		case <-w.stopCh:
			return
		case <-ctx.Done():
			return
		default:
			msg, err := w.queue.PopOutgoing(ctx, 5*time.Second)
			if err != nil {
				log.Printf("Error popping outgoing message: %v", err)
				time.Sleep(time.Second)
				continue
			}

			if msg == nil {
				continue
			}

			// Check rate limit before sending
			allowed, err := w.queue.CheckRateLimit(ctx, msg.LineAccountID)
			if err != nil {
				log.Printf("Error checking rate limit: %v", err)
			}

			if !allowed {
				log.Printf("Rate limited for LINE account %s, re-queuing message", msg.LineAccountID)
				// Re-queue the message
				if err := w.queue.PushOutgoing(ctx, msg); err != nil {
					log.Printf("Error re-queuing message: %v", err)
				}
				time.Sleep(100 * time.Millisecond)
				continue
			}

			func() {
				defer func() {
					if r := recover(); r != nil {
						reason := fmt.Sprintf("panic: %v", r)
						log.Printf("Recovered panic processing outgoing message %s: %v", msg.MessageID, r)
						if dlqErr := w.queue.PushOutgoingToDLQ(ctx, msg, reason); dlqErr != nil {
							log.Printf("Failed to push outgoing to DLQ: %v", dlqErr)
						}
					}
				}()
				if err := w.outgoingHandler(ctx, msg); err != nil {
					log.Printf("Error processing outgoing message: %v", err)
					if dlqErr := w.queue.PushOutgoingToDLQ(ctx, msg, err.Error()); dlqErr != nil {
						log.Printf("Failed to push outgoing to DLQ: %v", dlqErr)
					}
				}
			}()
		}
	}
}
