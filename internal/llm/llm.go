// Package llm asks a language model for ideas about a plot.
package llm

import "context"

// Request is one question for the model.
type Request struct {
	System string
	Prompt string
	// List asks for a list of separate items in place of one text.
	List bool
}

// Reply is the answer of the model.
type Reply struct {
	// Text is the answer when the request did not ask for a list.
	Text string
	// Items are the items of a list.
	Items []string
	// Model is the model that wrote the answer.
	Model string
}

// Assistant answers requests. The interface lets a test use a fake.
type Assistant interface {
	Complete(ctx context.Context, req Request) (Reply, error)
}
