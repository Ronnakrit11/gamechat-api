package queue

import (
	"log"
)

// SetupWorkerHandlers configures the worker with the appropriate handlers
func SetupWorkerHandlers(
	worker *Worker,
	incomingHandler MessageHandler,
	outgoingHandler OutgoingHandler,
) {
	if incomingHandler != nil {
		worker.SetIncomingHandler(incomingHandler)
		log.Println("Incoming message handler configured")
	}

	if outgoingHandler != nil {
		worker.SetOutgoingHandler(outgoingHandler)
		log.Println("Outgoing message handler configured")
	}
}
