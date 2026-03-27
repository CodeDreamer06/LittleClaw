package provider

import "context"

type FallbackProvider struct {
	message string
}

func NewFallbackProvider(message string) Provider {
	return &FallbackProvider{message: message}
}

func (p *FallbackProvider) Name() string {
	return "fallback"
}

func (p *FallbackProvider) DefaultModel() string {
	return "offline"
}

func (p *FallbackProvider) Stream(_ context.Context, _ CompletionRequest) (<-chan StreamEvent, <-chan error) {
	events := make(chan StreamEvent, 2)
	errs := make(chan error, 1)
	events <- StreamEvent{Kind: EventText, Text: p.message}
	events <- StreamEvent{Kind: EventDone}
	close(events)
	close(errs)
	return events, errs
}
