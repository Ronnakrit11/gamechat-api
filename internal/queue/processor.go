package queue

import (
	"context"
	"log"
)

// MessageProcessor handles the actual processing of queued messages
type MessageProcessor struct {
	// These will be set by the main application
	ProcessIncoming func(ctx context.Context, msg *IncomingMessage) error
	ProcessOutgoing func(ctx context.Context, msg *OutgoingMessage) error
}

// NewMessageProcessor creates a new message processor
func NewMessageProcessor() *MessageProcessor {
	return &MessageProcessor{}
}

// HandleIncoming processes an incoming message from the queue
func (p *MessageProcessor) HandleIncoming(ctx context.Context, msg *IncomingMessage) error {
	if p.ProcessIncoming == nil {
		log.Println("Warning: ProcessIncoming handler not set")
		return nil
	}
	return p.ProcessIncoming(ctx, msg)
}

// HandleOutgoing processes an outgoing message from the queue
func (p *MessageProcessor) HandleOutgoing(ctx context.Context, msg *OutgoingMessage) error {
	if p.ProcessOutgoing == nil {
		log.Println("Warning: ProcessOutgoing handler not set")
		return nil
	}
	return p.ProcessOutgoing(ctx, msg)
}
